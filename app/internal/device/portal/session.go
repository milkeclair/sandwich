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
	service = "org.freedesktop.portal.Desktop"
	root    = "/org/freedesktop/portal/desktop"
	remote  = "org.freedesktop.portal.RemoteDesktop."
	cast    = "org.freedesktop.portal.ScreenCast."
)

type (
	options = map[string]dbus.Variant
	Session struct {
		bus     *dbus.Conn
		obj     dbus.BusObject
		handle  dbus.ObjectPath
		events  chan *dbus.Signal
		layout  capture.Layout
		monitor capture.Display
		video   *stream
		outputs map[uint32]string
	}
)

func (s *Session) request(ctx context.Context, method string, opts options, args ...any) options {
	tag := "sandwich_" + rand.Text()
	opts["handle_token"] = dbus.MakeVariant(tag)
	owner := strings.ReplaceAll(strings.TrimPrefix(s.bus.Names()[0], ":"), ".", "_")
	expected := dbus.ObjectPath(root + "/request/" + owner + "/" + tag)
	var path dbus.ObjectPath
	if s.obj.CallWithContext(ctx, method, 0, append(args, opts)...).Store(&path) != nil || path != expected {
		return nil
	}
	for {
		select {
		case <-ctx.Done():
			s.bus.Object(service, path).Call("org.freedesktop.portal.Request.Close", dbus.FlagNoReplyExpected)
			return nil
		case signal := <-s.events:
			if signal == nil || signal.Name == "org.freedesktop.portal.Session.Closed" {
				return nil
			}
			if signal.Path != path || signal.Name != "org.freedesktop.portal.Request.Response" {
				continue
			}
			var status uint32
			var results options
			if dbus.Store(signal.Body, &status, &results) != nil || status != 0 {
				return nil
			}
			return results
		}
	}
}

func Open(parent context.Context, local string, restore Restore, canRestore func() bool) (*Session, string) {
	ctx, cancel := context.WithTimeout(parent, 45*time.Second)
	defer cancel()
	bus, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, noBus
	}
	s := &Session{bus: bus, obj: bus.Object(service, root), events: make(chan *dbus.Signal, 16)}
	bus.Signal(s.events)
	if bus.AddMatchSignalContext(ctx, dbus.WithMatchSender("org.freedesktop.DBus"), dbus.WithMatchInterface("org.freedesktop.DBus"), dbus.WithMatchMember("NameOwnerChanged"), dbus.WithMatchArg(0, service)) != nil {
		s.Close()
		return nil, noBus
	}
	if bus.AddMatchSignalContext(ctx, dbus.WithMatchSender(service), dbus.WithMatchPathNamespace(root)) != nil {
		s.Close()
		return nil, noBus
	}
	if reason := s.start(ctx, local, restore, canRestore); reason != "" {
		s.Close()
		return nil, reason
	}
	return s, ""
}

func (s *Session) start(ctx context.Context, local string, restore Restore, canRestore func() bool) string {
	virtual := hyprland(os.Getenv("XDG_CURRENT_DESKTOP"))
	serviceName := remote
	if virtual {
		serviceName = cast
	}
	created := s.request(ctx, serviceName+"CreateSession", options{"session_handle_token": dbus.MakeVariant("share_" + rand.Text())})
	name, ok := created["session_handle"].Value().(string)
	if !ok || !strings.HasPrefix(name, root+"/session/") || !dbus.ObjectPath(name).IsValid() {
		return noSession
	}
	s.handle = dbus.ObjectPath(name)
	if !virtual && s.request(ctx, remote+"SelectDevices", options{"types": dbus.MakeVariant(uint32(3))}, s.handle) == nil {
		return noInput
	}
	var selection Selection
	if virtual && restore != nil && s.persistent(ctx) {
		// 復元情報は取り出すと消えるため、仮想入力を使えない状態で消費しない。
		if canRestore == nil || !canRestore() {
			return noLogin
		}
		if ctx.Err() != nil {
			return noRestore
		}
		var err error
		selection, err = restore(ctx, local)
		if err != nil {
			return noRestore
		}
	}
	if s.request(ctx, cast+"SelectSources", selection.sources(), s.handle) == nil {
		return noSources
	}
	granted := s.request(ctx, serviceName+"Start", options{}, s.handle, "")
	if granted == nil {
		return noGrant
	}
	if !virtual && granted["devices"].Value() != uint32(3) {
		return noDevices
	}
	if virtual {
		names, ok := monitorNames(granted["streams"])
		if !ok {
			return noOutput
		}
		s.outputs = names
	}
	s.layout = displays(granted["streams"])
	if len(s.layout) == 0 {
		return noSize
	}
	if !selection.remember(ctx, granted) {
		return noRestore
	}
	return ""
}

func (s *Session) Active() bool {
	if !s.bus.Connected() {
		return false
	}
	for {
		select {
		case signal := <-s.events:
			if signal == nil || signal.Name == "org.freedesktop.DBus.NameOwnerChanged" || signal.Path == s.handle && signal.Name == "org.freedesktop.portal.Session.Closed" {
				s.bus.Close()
				return false
			}
		default:
			return true
		}
	}
}

func (s *Session) Screens() capture.Layout {
	if !s.Active() {
		return nil
	}
	return s.layout
}

func (s *Session) Notify(method string, args ...any) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	return s.obj.CallWithContext(ctx, remote+"Notify"+method, 0, append([]any{s.handle, options{}}, args...)...).Err == nil
}

func (s *Session) Close() {
	if s.handle != "" && s.bus.Connected() {
		s.bus.Object(service, s.handle).Call("org.freedesktop.portal.Session.Close", dbus.FlagNoReplyExpected)
	}
	s.bus.Close()
	if s.video != nil {
		s.video.close()
	}
}
