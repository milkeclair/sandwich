//go:build linux && !android && cgo

package portal

import (
	"context"
	"crypto/rand"
	"os"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

const (
	startTimeout    = 45 * time.Second
	notifyTimeout   = 300 * time.Millisecond
	signalBuffer    = 16
	keyboardPointer = uint32(3)
	service         = "org.freedesktop.portal.Desktop"
	root            = "/org/freedesktop/portal/desktop"
	remote          = "org.freedesktop.portal.RemoteDesktop."
	cast            = "org.freedesktop.portal.ScreenCast."
)

type (
	options = map[string]dbus.Variant
	Session struct {
		portalBus
		outputSet
		projection
	}
	portalBus struct {
		bus     *dbus.Conn
		desktop dbus.BusObject
		handle  dbus.ObjectPath
		events  chan *dbus.Signal
	}
	outputSet struct {
		extra   []*Session
		all     capture.Layout
		current *Session
	}
	projection struct {
		layout  capture.Layout
		monitor capture.Display
		video   *stream
		outputs map[uint32]string
	}
)

type Resume struct {
	Local   string
	Restore Restore
	Allowed func() bool
}

func Open(parent context.Context, resume Resume) (*Session, string) {
	ctx, cancel := context.WithTimeout(parent, startTimeout)
	defer cancel()

	session, failure := connect(ctx)
	if session == nil {
		return nil, failure
	}

	if reason := session.start(ctx, resume); reason != "" {
		session.Close()

		return nil, reason
	}

	return session, ""
}

func connect(ctx context.Context) (*Session, string) {
	bus, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, noBus
	}

	session := &Session{bus: bus, desktop: bus.Object(service, root), events: make(chan *dbus.Signal, signalBuffer)}
	bus.Signal(session.events)

	if bus.AddMatchSignalContext(ctx, dbus.WithMatchSender("org.freedesktop.DBus"), dbus.WithMatchInterface("org.freedesktop.DBus"), dbus.WithMatchMember("NameOwnerChanged"), dbus.WithMatchArg(0, service)) != nil {
		session.Close()

		return nil, noBus
	}

	if bus.AddMatchSignalContext(ctx, dbus.WithMatchSender(service), dbus.WithMatchPathNamespace(root)) != nil {
		session.Close()

		return nil, noBus
	}

	return session, ""
}

func (s *Session) start(ctx context.Context, resume Resume) string {
	virtual := hyprland(os.Getenv("XDG_CURRENT_DESKTOP"))

	serviceName := remote
	if virtual {
		serviceName = cast
	}

	if failure := s.create(ctx, serviceName); failure != "" {
		return failure
	}

	if !virtual && s.request(ctx, call{method: remote + "SelectDevices", opts: options{"types": dbus.MakeVariant(keyboardPointer)}, args: []any{s.handle}}) == nil {
		return noInput
	}

	var selection Selection

	if virtual && resume.Restore != nil && s.persistent(ctx) {
		var failure string

		selection, failure = resume.selection(ctx)
		if failure != "" {
			return failure
		}
	}

	if virtual {
		return s.shareOutputs(ctx, selection)
	}

	return s.share(ctx, share{service: serviceName})
}

func (s *Session) create(ctx context.Context, serviceName string) string {
	created := s.request(ctx, call{method: serviceName + "CreateSession", opts: options{"session_handle_token": dbus.MakeVariant("share_" + rand.Text())}})

	name, ok := created["session_handle"].Value().(string)
	if !ok || !strings.HasPrefix(name, root+"/session/") || !dbus.ObjectPath(name).IsValid() {
		return noSession
	}

	s.handle = dbus.ObjectPath(name)

	return ""
}

func (resume Resume) selection(ctx context.Context) (Selection, string) {
	// 復元情報は取り出すと消えるため、仮想入力を使えない状態で消費しない。
	if resume.Allowed == nil || !resume.Allowed() {
		return Selection{}, noLogin
	}

	if ctx.Err() != nil {
		return Selection{}, noRestore
	}

	selection, err := resume.Restore(ctx, resume.Local)
	if err != nil {
		return Selection{}, noRestore
	}

	return selection, ""
}
