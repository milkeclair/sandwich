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

	"github.com/coder/websocket"
)

type Client struct {
	mu         sync.Mutex
	origin     string
	transport  http.RoundTripper
	login      func(context.Context, string, func(string) error) (string, error)
	active     *connection
	credential string
}
type connection struct {
	id     string
	cancel context.CancelFunc
	out    chan string
}
type command struct{ ID, Action, Path, Data string }
type event struct{ ID, Kind, Data string }

var route = regexp.MustCompile(`^/v2/(host|viewer)/[1-9][0-9]{8}$`)

func New(origin string) *Client { return &Client{origin: origin, login: authorize} }
func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.active != nil {
		c.active.cancel()
		c.active = nil
	}
	c.credential = ""
}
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
		s := &connection{cmd.ID, cancel, make(chan string, 8)}
		c.active = s
		go c.run(ctx, s, cmd.Path, c.credential, open, reply)
		return
	}
	s := c.active
	if s == nil || cmd.ID != s.id {
		return
	}
	if cmd.Action == "close" {
		s.cancel()
		c.active = nil
		return
	}
	if cmd.Action == "send" && len(cmd.Data) <= 55000 {
		select {
		case s.out <- cmd.Data:
		default:
			s.cancel()
		}
	}
}
func (c *Client) run(ctx context.Context, s *connection, path, key string, open func(string) error, reply func(string)) {
	notify := func(kind, data string) {
		encoded, _ := json.Marshal(event{s.id, kind, data})
		reply(string(encoded))
	}
	reason := "failed"
	defer func() {
		s.cancel()
		c.mu.Lock()
		if c.active == s {
			c.active = nil
		}
		c.mu.Unlock()
		notify("close", reason)
	}()
	if key == "" {
		notify("login", "")
		var err error
		key, err = c.login(ctx, c.origin, open)
		if err != nil || ctx.Err() != nil {
			reason = "login"
			return
		}
	}
	origin := strings.TrimSuffix(c.origin, "/")
	headers := http.Header{"Origin": {origin}, "Cookie": {"CF_Authorization=" + key}}
	dial, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	ws, res, err := websocket.Dial(dial, "wss://"+strings.TrimPrefix(origin, "https://")+path, &websocket.DialOptions{HTTPHeader: headers, HTTPClient: &http.Client{CheckRedirect: client.CheckRedirect, Transport: c.transport}})
	c.mu.Lock()
	if c.active == s {
		if err == nil || res != nil && res.StatusCode == http.StatusConflict {
			c.credential = key
		}
		if res != nil && (res.StatusCode == 401 || res.StatusCode == 403 || res.StatusCode/100 == 3) {
			c.credential = ""
			reason = "login"
		}
	}
	c.mu.Unlock()
	if err != nil {
		return
	}
	defer ws.CloseNow()
	ws.SetReadLimit(55000)
	notify("open", "")
	go write(ctx, s, ws)
	for ctx.Err() == nil {
		kind, data, err := ws.Read(ctx)
		if err != nil {
			var end websocket.CloseError
			if errors.As(err, &end) {
				reason = end.Reason
			}
			return
		}
		if kind != websocket.MessageText || !json.Valid(data) {
			return
		}
		notify("message", string(data))
	}
}
func write(ctx context.Context, s *connection, ws *websocket.Conn) {
	for {
		select {
		case <-ctx.Done():
			return
		case data := <-s.out:
			if ws.Write(ctx, websocket.MessageText, []byte(data)) != nil {
				s.cancel()
				return
			}
		}
	}
}
