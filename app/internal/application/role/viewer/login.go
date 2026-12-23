//go:build freerdp && cgo

package viewer

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"time"

	"github.com/milkeclair/sandwich/app/internal/transport/rdp"
)

type challenge struct {
	token   string
	ready   chan struct{}
	account rdp.Account
}

// Prompt は接続先の証明書を検証した後に呼ぶ。応答を通常の入力キューには積まない。
func (p *Panel) Prompt(show func(string, string)) rdp.Prompt {
	return func(ctx context.Context, host string) (rdp.Account, error) {
		const timeout = 3 * time.Minute
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		token := rand.Text()
		request := &challenge{token: token, ready: make(chan struct{})}
		p.mu.Lock()
		if p.closed || p.login != nil || ctx.Err() != nil || p.sent != 0 || show == nil {
			p.mu.Unlock()

			return rdp.Account{}, context.Canceled
		}

		p.login = request
		p.mu.Unlock()
		show(host, token)

		select {
		case <-request.ready:
		case <-ctx.Done():
		}

		p.mu.Lock()
		defer p.mu.Unlock()

		p.login = nil
		if p.closed || ctx.Err() != nil || request.account.Password == nil {
			clear(request.account.Password)

			return rdp.Account{}, context.Canceled
		}

		return request.account, nil
	}
}

// Login は今回の画面に対する最初の回答だけを受け取る。
func (p *Panel) Login(raw string) {
	const limit = 16384

	var reply struct {
		ID, Token, User, Domain, Password string
		Cancel                            bool
	}
	if len(raw) > limit || json.Unmarshal([]byte(raw), &reply) != nil || reply.ID != p.id {
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	req := p.login
	if p.closed || req == nil || reply.Token == "" || reply.Token != req.token {
		return
	}

	req.token = ""
	if !reply.Cancel {
		req.account = rdp.Account{User: reply.User, Domain: reply.Domain, Password: []byte(reply.Password)}
	}

	close(req.ready)
}
