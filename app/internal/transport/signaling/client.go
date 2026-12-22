package signaling

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/deviceid"
)

// Client は仲介先単位で接続と本人確認を扱います。
type Client struct {
	mu            sync.Mutex
	origin        string
	transport     http.RoundTripper
	login         func(context.Context, string, func(string) error) (string, error)
	active        *connection
	viewing       *connection
	enrollment    string
	paused        bool
	credential    string
	store         Vault
	Receiver      func(context.Context) (*Receiver, error)
	Registration  func(bool)
	ViewerRevoked func()
}
type connection struct {
	receiver *Receiver
	lease    *time.Timer
	host     bool
	verify   bool
	id       string
	cancel   context.CancelFunc
	out      chan string
	online   chan struct{}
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
	c.stopViewing()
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
	c.mu.Lock()
	host := strings.HasPrefix(cmd.Path, "/v2/host/")
	if c.paused && cmd.Action == "connect" && host {
		c.mu.Unlock()
		raw, _ := json.Marshal(event{cmd.ID, "close", "paused"})
		reply(string(raw))
		return
	}
	defer c.mu.Unlock()
	if cmd.Action == "connect" && route.MatchString(cmd.Path) {
		c.stopViewing()
		if c.active != nil {
			c.active.cancel()
		}
		ctx, cancel := context.WithCancel(context.Background())
		s := &connection{host: host, verify: host && cmd.Data == "verify", id: cmd.ID, cancel: cancel, out: make(chan string, queueSize)}
		c.enrollment = ""
		c.active = s
		go c.run(ctx, s, cmd.Path, "", open, reply)
		return
	}
	if cmd.Action == "close" && c.viewing != nil && c.viewing.id == cmd.ID {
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
			if reason == "unregistered" {
				c.enrollment = link.purpose()
			}
			if reason == "revoked" && c.Registration != nil {
				c.Registration(false)
			}
			if reason == "viewer_revoked" && c.ViewerRevoked != nil {
				c.ViewerRevoked()
			}
			c.active = nil
		}
		c.mu.Unlock()
		notify("close", reason)
	}()
	if err := c.prepare(ctx, link, path); err != nil {
		reason = "storage"
		return
	}
	if link.receiver == nil && key == "" {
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

// Busy は本人確認を含む仲介先への接続中に true を返します。
func (c *Client) Busy() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.active != nil
}

// ClaimEnrollment は未登録通知の後の一度だけ、登録操作を受け付ける。
func (c *Client) ClaimEnrollment(action string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.active != nil || c.enrollment == "" || c.enrollment != action {
		return false
	}
	c.enrollment = ""
	return true
}

// SetPaused は受信待機の再試行だけを終了し、操作側からの発信は維持する。
func (c *Client) SetPaused(paused bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.paused = paused
	if paused && c.active != nil && c.active.host {
		c.active.cancel()
		c.active = nil
	}
}

func (link *connection) purpose() string {
	if link.host {
		return "enroll-host"
	}
	return "enroll"
}
