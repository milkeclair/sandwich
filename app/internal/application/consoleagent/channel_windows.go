//go:build windows && amd64

package consoleagent

import (
	"context"
	"errors"
	"os"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
)

// Prepare はホスト画面から許可した操作チャネルを準備する。
func Prepare(ctx context.Context, approved func() bool) (input.AdministrativeChannel, error) {
	channel, err := Launch(ctx, approved)
	if err != nil {
		return nil, err
	}

	return channel, nil
}

type Channel struct {
	channelLifetime
	channelConsent
	pipe *winconsole.ConsolePipe
	peer *winconsole.ConsolePeer
}

type channelLifetime struct {
	ctx      context.Context
	cancel   context.CancelFunc
	approved func() bool
	once     sync.Once
	closeErr error
}

type channelConsent struct {
	consentMu sync.Mutex
	consent   *consentRelay
}

func (channel *Channel) Close() error {
	channel.once.Do(func() {
		channel.cancel()
		channel.closeErr = errors.Join(channel.pipe.Close(), channel.peer.Close())
		channel.consentMu.Lock()
		relay := channel.consent
		channel.consent = nil
		channel.consentMu.Unlock()

		if relay != nil {
			channel.closeErr = errors.Join(channel.closeErr, relay.Close())
		}
	})

	return channel.closeErr
}

// TakeConsentRelay transfers the optional UAC relay to the currently authenticated share.
func (channel *Channel) TakeConsentRelay() ConsentRelay {
	channel.consentMu.Lock()
	defer channel.consentMu.Unlock()

	if channel.ctx.Err() != nil || channel.consent == nil {
		return nil
	}

	relay := channel.consent
	channel.consent = nil

	return relay
}

func (channel *Channel) SetDeadline(deadline time.Time) error {
	return channel.pipe.SetDeadline(deadline)
}

func (channel *Channel) Write(message []byte) (int, error) {
	if channel.ctx.Err() != nil || !channel.approved() {
		_ = channel.Close()

		return 0, os.ErrPermission
	}

	return channel.pipe.Write(message)
}
