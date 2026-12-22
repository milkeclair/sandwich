package signaling

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/deviceid"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

type account struct {
	origin     string
	transport  http.RoundTripper
	login      func(context.Context, string, func(string) error) (string, error)
	credential string
	store      Vault
	enrollment string
}

type activity struct {
	mu      sync.Mutex
	active  *connection
	startup *startup
	viewing *connection
	paused  bool
}

type registrationHooks struct {
	StartupStatus func(string)
	Receiver      func(context.Context) (*Receiver, error)
	Registration  func(bool)
	ViewerRevoked func()
	SignHost      func(context.Context, string, string) (string, string, error)
}

type sharingHooks struct {
	Start         func(string, func(string))
	CancelPending func(string)
	Answer        func(string, string) bool
	CanApprove    func() bool
	CanShare      func() bool

	Reveal  func(context.Context, string, Owner, authentication.Proof, bool) (authentication.Proof, Decision, error)
	Inspect func(context.Context, string, Incoming) (authentication.Proof, Decision, error)
}

type recoveryHooks struct {
	Recovery  *Recovery
	AnswerRDP func(context.Context, authentication.Description) (*peer.Link, authentication.Description, error)
	ViewRDP   func(string, *peer.Link)
	AnswerVNC func(context.Context, authentication.Description) (*peer.Link, authentication.Description, error)
	ViewVNC   func(string, *peer.Link)
}

// Client は仲介先単位で接続と本人確認を扱います。
type Client struct {
	account
	activity
	registrationHooks
	sharingHooks
	recoveryHooks
}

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
	c.stopViewing()
	c.cancelStartup()

	if c.active != nil {
		c.active.cancel()
		c.active = nil
	}

	c.credential = ""
	c.enrollment = ""
}

// Handle は接続IDが異なる送信や切断を無視します。
func (c *Client) Handle(raw string, open func(string) error, reply func(string)) {
	var cmd command
	if len(raw) > 65000 || json.Unmarshal([]byte(raw), &cmd) != nil || len(cmd.ID) != 36 {
		return
	}

	if cmd.Action == "connect" && route.MatchString(cmd.Path) {
		c.connect(cmd, open, reply)

		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if cmd.Action == closeType && c.viewing != nil && c.viewing.id == cmd.ID {
		c.stopViewing()
	}

	link := c.active
	if link == nil || cmd.ID != link.id {
		return
	}

	if cmd.Action == "online" && link.online != nil {
		close(link.online)
		link.online = nil

		return
	}

	if cmd.Action == closeType {
		link.cancel()
		c.active = nil

		return
	}

	if cmd.Action == "send" && len(cmd.Data) <= messageLimit {
		if !link.permits(cmd.Data) {
			return
		}

		select {
		case link.out <- cmd.Data:
		default:
			link.cancel()
		}
	}
}

func (c *Client) connect(cmd command, open func(string) error, reply func(string)) {
	c.mu.Lock()

	host := strings.HasPrefix(cmd.Path, "/v2/host/")
	if c.paused && host {
		c.mu.Unlock()
		raw, _ := json.Marshal(event{cmd.ID, closeType, "paused"})
		reply(string(raw))

		return
	}

	if start := c.startup; start != nil && start.path == cmd.Path && cmd.Data == "" && cmd.Expected == nil {
		c.startup = nil
		if c.active != nil {
			c.active.id = cmd.ID
		}

		c.mu.Unlock()
		start.attach(cmd.ID, reply)

		return
	}

	defer c.mu.Unlock()
	c.cancelStartup()
	c.stopViewing()

	if c.active != nil {
		c.active.cancel()
	}

	ctx, cancel := context.WithCancel(context.Background())
	s := &connection{nonce: cmd.Local, expected: cmd.Expected, desktopOnly: cmd.DesktopOnly, name: cmd.Name, host: host, verify: host && cmd.Data == "verify", id: cmd.ID, cancel: cancel, out: make(chan string, queueSize)}
	c.enrollment = ""
	c.active = s
	go c.run(ctx, s, cmd.Path, "", open, reply)
}

func (c *Client) run(ctx context.Context, link *connection, path, key string, open func(string) error, reply func(string)) {
	notify := func(kind, payload string) {
		if link.startup != nil {
			link.startup.notify(kind, payload)

			return
		}

		encoded, _ := json.Marshal(event{link.id, kind, payload})
		reply(string(encoded))
	}
	reason := reasonFailed
	defer func() {
		c.finish(link, reason, notify)
	}()

	if err := c.prepare(ctx, link, path); err != nil {
		reason = reasonStorage
		if errors.Is(err, ErrInUse) {
			reason = "in_use"
		}

		return
	}

	if link.receiver == nil && key == "" {
		c.mu.Lock()
		var err error
		key, err = c.restore()
		c.mu.Unlock()

		if err != nil {
			reason = reasonStorage

			return
		}
	}

	reason = c.exchangeLoop(ctx, link, path, key, open, notify)
}
