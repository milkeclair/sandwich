package signaling

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/deviceid"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

type account struct {
	origin     string
	transport  http.RoundTripper
	login      func(context.Context, string, func(string) error) (loginResult, error)
	credential string
	store      Vault
	enrollment string
	handoff    bool
}

type activity struct {
	mu      sync.Mutex
	active  *connection
	startup *startup
	viewing *connection
	paused  bool
}

type registrationHooks struct {
	Nickname      func(context.Context) (string, error)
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

	Reveal  func(context.Context, Verification) (authentication.Proof, Decision, error)
	Inspect func(context.Context, string, Incoming) (authentication.Proof, Decision, error)
}

type recoveryHooks struct {
	Recovery             *Recovery
	AnswerRDP            func(context.Context, authentication.Description) (*peer.Link, authentication.Description, error)
	ViewRDP              func(string, *peer.Link)
	AnswerVNC            func(context.Context, authentication.Description) (*peer.Link, authentication.Description, error)
	ViewVNC              func(string, *peer.Link)
	AnswerPhysicalSignIn func(context.Context, authentication.Description) (*peer.Link, authentication.Description, error)
	ViewPhysicalSignIn   func(string, *peer.Link)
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

type Window struct {
	Open  func(string) error
	Reply func(string)
}

// Handle は接続IDが異なる送信や切断を無視します。
func (c *Client) Handle(raw string, window Window) {
	var cmd command
	if len(raw) > 65000 || json.Unmarshal([]byte(raw), &cmd) != nil || len(cmd.ID) != 36 {
		return
	}

	if cmd.Action == "connect" && route.MatchString(cmd.Path) {
		c.connect(cmd, window)

		return
	}

	c.dispatch(cmd)
}

func (c *Client) dispatch(cmd command) {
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

	if cmd.Action == "send" {
		link.submit(cmd.Data)
	}
}

func (link *connection) submit(payload string) {
	if len(payload) > messageLimit || !link.permits(payload) {
		return
	}

	select {
	case link.out <- payload:
	default:
		link.cancel()
	}
}
