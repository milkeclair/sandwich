package signaling

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/milkeclair/sandwich/app/internal/application/session"
	"github.com/milkeclair/sandwich/app/internal/security/deviceid"
)

// Client は仲介先単位で接続と本人確認を扱います。
type Client struct {
	mu         sync.Mutex
	origin     string
	transport  http.RoundTripper
	login      func(context.Context, string, func(string) error) (string, error)
	active     *connection
	credential string
	store      Vault
}
type connection struct {
	id     string
	cancel context.CancelFunc
	out    chan string
}
type (
	command struct{ ID, Action, Path, Data string }
	event   struct{ ID, Kind, Data string }
)

var route = regexp.MustCompile(`^/v2/(host|viewer)/` + deviceid.Pattern + `$`)

const (
	queueSize    = 8
	dialTimeout  = 20 * time.Second
	messageLimit = 55000
)

// New は同時接続を1件に制限します。
func New(origin string) *Client { return &Client{origin: origin, login: authorize} }

// Close は未完了の認証を中断します。保存済みの認証を削除するにはLogoutを使います。
func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.active != nil {
		c.active.cancel()
		c.active = nil
	}
	c.credential = ""
}

// Handle は接続IDが異なる送信や切断を無視します。
func (c *Client) Handle(raw string, open func(string) error, reply func(string)) {
	var cmd command
	if len(raw) > 65000 || json.Unmarshal([]byte(raw), &cmd) != nil || len(cmd.ID) != 36 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if cmd.Action == "connect" && route.MatchString(cmd.Path) {
		if c.active != nil {
			c.active.cancel()
		}
		ctx, cancel := context.WithCancel(context.Background())
		s := &connection{cmd.ID, cancel, make(chan string, queueSize)}
		c.active = s
		go c.run(ctx, s, cmd.Path, "", open, reply)
		return
	}
	link := c.active
	if link == nil || cmd.ID != link.id {
		return
	}
	if cmd.Action == "close" {
		link.cancel()
		c.active = nil
		return
	}
	if cmd.Action == "send" && len(cmd.Data) <= messageLimit {
		select {
		case link.out <- cmd.Data:
		default:
			link.cancel()
		}
	}
}

func (c *Client) run(ctx context.Context, link *connection, path, key string, open func(string) error, reply func(string)) {
	notify := func(kind, data string) {
		encoded, _ := json.Marshal(event{link.id, kind, data})
		reply(string(encoded))
	}
	reason := "failed"
	defer func() {
		link.cancel()
		c.mu.Lock()
		if c.active == link {
			c.active = nil
		}
		c.mu.Unlock()
		notify("close", reason)
	}()
	if key == "" {
		c.mu.Lock()
		var err error
		key, err = c.restore()
		c.mu.Unlock()
		if err != nil {
			reason = "storage"
			return
		}
	}
	reason = c.exchangeLoop(ctx, link, path, key, open, notify)
}

func (c *Client) exchangeLoop(ctx context.Context, link *connection, path, key string, open func(string) error, notify func(string, string)) string {
	reason := "failed"
	flow := session.New(strings.HasPrefix(path, "/v2/host/"))
	canRenew := key != ""
	for ctx.Err() == nil {
		if key == "" {
			notify("login", "")
			var err error
			key, err = c.login(ctx, c.origin, open)
			if err != nil || ctx.Err() != nil {
				return "login"
			}
			c.mu.Lock()
			if c.active == link {
				err = c.save(key)
			}
			c.mu.Unlock()
			if err != nil {
				return "storage"
			}
		}
		reason = c.exchange(ctx, link, path, key, flow, notify)
		if reason == "login" && canRenew {
			key = ""
			canRenew = false
			continue
		}
		if reason != "failed" || ctx.Err() != nil {
			return reason
		}
		delay := flow.Retry()
		if delay == 0 {
			return reason
		}
		// 受付が成立した後の再接続では、初回ログインで得た認証も更新対象になる。
		canRenew = true
		notify("retry", strconv.Itoa(int(delay/time.Second)))
		select {
		case <-ctx.Done():
			return reason
		case <-time.After(delay):
		}
	}
	return reason
}

func (c *Client) exchange(ctx context.Context, link *connection, path, key string, flow *session.Exchange, notify func(string, string)) string {
	socket, reason := c.dial(ctx, link, path, key)
	if socket == nil {
		return reason
	}
	defer func() { _ = socket.CloseNow() }()
	socket.SetReadLimit(messageLimit)
	attempt, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		write(attempt, link, socket, flow, cancel)
	}()
	defer func() { cancel(); <-done }()
	notify("open", "")
	for attempt.Err() == nil {
		kind, data, err := socket.Read(attempt)
		if err != nil {
			var end websocket.CloseError
			if errors.As(err, &end) && end.Reason != "" && end.Reason != "login" {
				return end.Reason
			}
			return "failed"
		}
		if kind != websocket.MessageText || !flow.Receive(data) {
			return "invalid"
		}
		notify("message", string(data))
	}
	return "failed"
}

func write(ctx context.Context, link *connection, socket *websocket.Conn, flow *session.Exchange, cancel context.CancelFunc) {
	for {
		select {
		case <-ctx.Done():
			return
		case data := <-link.out:
			if !flow.Send(data) || socket.Write(ctx, websocket.MessageText, []byte(data)) != nil {
				cancel()
				return
			}
		}
	}
}

func (c *Client) dial(ctx context.Context, link *connection, path, key string) (*websocket.Conn, string) {
	reason := "failed"
	origin := strings.TrimSuffix(c.origin, "/")
	headers := http.Header{"Origin": {origin}, "Cookie": {"CF_Authorization=" + key}}
	dial, cancel := context.WithTimeout(ctx, dialTimeout)
	defer cancel()
	// coder/websocket が応答を閉じ、101以外では診断用のコピーを返す。
	socket, res, err := websocket.Dial(dial, "wss://"+strings.TrimPrefix(origin, "https://")+path, &websocket.DialOptions{HTTPHeader: headers, HTTPClient: &http.Client{CheckRedirect: client.CheckRedirect, Transport: c.transport}}) //nolint:bodyclose // 接続後のストリームはwsが所有する。
	c.mu.Lock()
	if c.active == link {
		if res != nil {
			switch res.StatusCode {
			case http.StatusConflict:
				reason = "busy"
			case http.StatusNotFound:
				reason = "unavailable"
			case http.StatusTooManyRequests:
				reason = "limited"
			}
		}
		if res != nil && (res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden || res.StatusCode/100 == 3) {
			reason = "denied"
			if loginRequired(res) {
				reason = "login"
			}
		}
	}
	c.mu.Unlock()
	if err != nil {
		return nil, reason
	}
	return socket, reason
}

// Busy は本人確認を含む仲介先への接続中に true を返します。
func (c *Client) Busy() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.active != nil
}
