//go:build linux && !android && cgo

package portal

import (
	"context"
	"crypto/rand"
	"image"
	"os"
	"slices"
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

func Open(parent context.Context) (*Session, string) {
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
	if reason := s.start(ctx); reason != "" {
		s.Close()
		return nil, reason
	}
	return s, ""
}

type node struct {
	ID    uint32
	Props options
}
type size struct{ W, H int32 }

func (s *Session) start(ctx context.Context) string {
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
	if s.request(ctx, cast+"SelectSources", options{"types": dbus.MakeVariant(uint32(1)), "multiple": dbus.MakeVariant(true)}, s.handle) == nil {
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
	return ""
}

// ポータルの座標はノードごとに独立している。デスクトップ上の位置を加算すると二重にずれる。
func displays(value dbus.Variant) capture.Layout {
	var nodes []node
	if value.Value() == nil || value.Store(&nodes) != nil {
		return nil
	}
	var layout capture.Layout
	seen := map[uint32]bool{}
	for _, item := range nodes {
		if item.ID == 0 || seen[item.ID] {
			return nil
		}
		seen[item.ID] = true
		dimensions, ok := item.Props["logical_size"]
		if !ok {
			dimensions = item.Props["size"]
		}
		var dims size
		if dimensions.Value() == nil || dimensions.Store(&dims) != nil || dims.W <= 0 || dims.H <= 0 || dims.W > 8192 || dims.H > 8192 {
			return nil
		}
		layout = append(layout, capture.Display{ID: item.ID, Bounds: image.Rect(0, 0, int(dims.W), int(dims.H))})
	}
	return layout
}

func (s *Session) selectStream(m capture.Display) bool {
	if !slices.Contains(s.layout, m) {
		return false
	}
	if s.video != nil {
		if m == s.monitor {
			return true
		}
		s.video.close()
		s.video = nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	s.monitor = m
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
