//go:build linux && !android && cgo && integration

package host

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/godbus/dbus/v5"
)

const (
	path    = "/org/freedesktop/portal/desktop"
	service = "org.freedesktop.portal.Desktop"
)

type (
	options    = map[string]dbus.Variant
	screenCast struct {
		bus    *dbus.Conn
		opened chan struct{}
	}
)

func (s screenCast) reply(sender dbus.Sender, opts, values options) (dbus.ObjectPath, *dbus.Error) {
	owner := strings.ReplaceAll(strings.TrimPrefix(string(sender), ":"), ".", "_")
	request := dbus.ObjectPath(path + "/request/" + owner + "/" + opts["handle_token"].Value().(string))
	if err := s.bus.Emit(request, "org.freedesktop.portal.Request.Response", uint32(0), values); err != nil {
		return "", dbus.MakeFailedError(err)
	}
	return request, nil
}

func (s screenCast) CreateSession(sender dbus.Sender, opts options) (dbus.ObjectPath, *dbus.Error) {
	return s.reply(sender, opts, options{"session_handle": dbus.MakeVariant(path + "/session/test")})
}

func (s screenCast) SelectSources(sender dbus.Sender, _ dbus.ObjectPath, opts options) (dbus.ObjectPath, *dbus.Error) {
	return s.reply(sender, opts, options{})
}

func (s screenCast) Start(sender dbus.Sender, _ dbus.ObjectPath, _ string, opts options) (dbus.ObjectPath, *dbus.Error) {
	type stream struct {
		ID    uint32
		Props options
	}
	streams := []stream{{ID: 125, Props: options{"source_type": dbus.MakeVariant(uint32(1)), "size": dbus.MakeVariant(struct{ Width, Height int32 }{1280, 800}), "mapping_id": dbus.MakeVariant("Virtual-1")}}}
	return s.reply(sender, opts, options{"streams": dbus.MakeVariant(streams)})
}

func (s screenCast) OpenPipeWireRemote(_ dbus.ObjectPath, _ options) (dbus.UnixFD, *dbus.Error) {
	close(s.opened)
	return 0, dbus.MakeFailedError(context.Canceled)
}

func TestNoCaptureBeforeAnswer(t *testing.T) {
	t.Setenv("XDG_CURRENT_DESKTOP", "Hyprland")
	t.Setenv("XDG_SESSION_TYPE", "wayland")
	bus, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	defer bus.Close()
	result, err := bus.RequestName(service, dbus.NameFlagDoNotQueue)
	if err != nil || result != dbus.RequestNameReplyPrimaryOwner {
		t.Fatal(result, err)
	}
	portal := screenCast{bus, make(chan struct{})}
	if err = bus.Export(portal, path, "org.freedesktop.portal.ScreenCast"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	offered := false
	session := Session{}
	session.run(ctx, cancel, testID, make(chan message), func(raw string) {
		var reply struct{ Kind string }
		if json.Unmarshal([]byte(raw), &reply) == nil && reply.Kind == "offer" {
			offered = true
			cancel()
		}
	})
	select {
	case <-portal.opened:
		t.Fatal("接続応答の検証前にPipeWireを開いた")
	default:
		if !offered {
			t.Fatal("接続要求に到達しなかった")
		}
	}
}
