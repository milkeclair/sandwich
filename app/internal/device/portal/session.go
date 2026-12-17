//go:build linux && !android && cgo

package portal

import (
	"context"
	"crypto/rand"
	"image"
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
		monitor capture.Display
		video   *stream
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

func Open(parent context.Context) *Session {
	ctx, cancel := context.WithTimeout(parent, 45*time.Second)
	defer cancel()
	bus, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil
	}
	s := &Session{bus: bus, obj: bus.Object(service, root), events: make(chan *dbus.Signal, 16)}
	bus.Signal(s.events)
	if bus.AddMatchSignalContext(ctx, dbus.WithMatchSender(service), dbus.WithMatchPathNamespace(root)) != nil || !s.start(ctx) {
		s.Close()
		return nil
	}
	return s
}

type node struct {
	ID    uint32
	Props options
}
type size struct{ W, H int32 }

func (s *Session) start(ctx context.Context) bool {
	created := s.request(ctx, remote+"CreateSession", options{"session_handle_token": dbus.MakeVariant("share_" + rand.Text())})
	name, ok := created["session_handle"].Value().(string)
	if !ok || !strings.HasPrefix(name, root+"/session/") || !dbus.ObjectPath(name).IsValid() {
		return false
	}
	s.handle = dbus.ObjectPath(name)
	if s.request(ctx, remote+"SelectDevices", options{"types": dbus.MakeVariant(uint32(3))}, s.handle) == nil {
		return false
	}
	if s.request(ctx, cast+"SelectSources", options{"types": dbus.MakeVariant(uint32(1)), "multiple": dbus.MakeVariant(false)}, s.handle) == nil {
		return false
	}
	granted := s.request(ctx, remote+"Start", options{}, s.handle, "")
	if granted["devices"].Value() != uint32(3) {
		return false
	}
	var nodes []node
	if granted["streams"].Store(&nodes) != nil || len(nodes) != 1 || nodes[0].ID == 0 {
		return false
	}
	var dims size
	if nodes[0].Props["size"].Store(&dims) != nil || dims.W <= 0 || dims.H <= 0 || dims.W > 8192 || dims.H > 8192 {
		return false
	}
	s.monitor = capture.Display{ID: nodes[0].ID, Bounds: image.Rect(0, 0, int(dims.W), int(dims.H))}
	var fd dbus.UnixFD
	if s.obj.CallWithContext(ctx, cast+"OpenPipeWireRemote", 0, s.handle, options{}).Store(&fd) != nil {
		return false
	}
	file := os.NewFile(uintptr(fd), "portal")
	if file == nil {
		return false
	}
	defer file.Close()
	s.video = openStream(int(fd), s.monitor)
	return s.video != nil
}

func (s *Session) Active() bool {
	if !s.bus.Connected() {
		return false
	}
	for {
		select {
		case signal := <-s.events:
			if signal == nil || signal.Path == s.handle && signal.Name == "org.freedesktop.portal.Session.Closed" {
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
	return capture.Layout{s.monitor}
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
