//go:build linux && !android && cgo && integration

package host

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/milkeclair/sandwich/app/internal/device/portal"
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

func (s screenCast) Get(_, _ string) (dbus.Variant, *dbus.Error) {
	return dbus.MakeVariant(uint32(4)), nil
}

func startCast(t *testing.T) screenCast {
	t.Helper()
	t.Setenv("XDG_CURRENT_DESKTOP", "Hyprland")
	t.Setenv("XDG_SESSION_TYPE", "wayland")
	bus, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = bus.Close() })
	result, err := bus.RequestName(service, dbus.NameFlagDoNotQueue)
	if err != nil || result != dbus.RequestNameReplyPrimaryOwner {
		t.Fatal(result, err)
	}
	portal := screenCast{bus, make(chan struct{})}
	if err = bus.Export(portal, path, "org.freedesktop.portal.ScreenCast"); err != nil {
		t.Fatal(err)
	}
	if err = bus.Export(portal, path, "org.freedesktop.DBus.Properties"); err != nil {
		t.Fatal(err)
	}
	return portal
}

func TestUnavailableLoginPreservesSelection(t *testing.T) {
	startCast(t)
	t.Setenv("XDG_SESSION_ID", "1")
	t.Setenv("DBUS_SYSTEM_BUS_ADDRESS", "unix:path="+filepath.Join(t.TempDir(), "unavailable"))
	d := desktop{local: testID, restore: func(context.Context, string) (portal.Selection, error) {
		t.Error("ログイン状態を確認できないまま復元情報を取り出した")
		return portal.Selection{}, context.Canceled
	}}
	if d.open(t.Context()) == "" {
		d.close()
		t.Fatal("共有を開始した")
	}
}

func TestNoCaptureBeforeAnswer(t *testing.T) {
	portal := startCast(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	offered := false
	session := Session{Offer: func(string, string) bool {
		offered = true
		cancel()
		return false
	}}
	session.run(ctx, sharing{cancel: cancel, local: testID, answer: make(chan string), notify: func(string, string) {}})
	select {
	case <-portal.opened:
		t.Fatal("接続応答の検証前にPipeWireを開いた")
	default:
		if !offered {
			t.Fatal("接続要求に到達しなかった")
		}
	}
}

func TestActiveLoginRestoresSelection(t *testing.T) {
	startCast(t)
	restored := false
	restore := func(context.Context, string) (portal.Selection, error) {
		restored = true
		return portal.Selection{}, nil
	}
	session, reason := portal.Open(t.Context(), portal.Resume{Local: testID, Restore: restore, Allowed: func() bool { return true }})
	if session == nil {
		t.Fatal(reason)
	}
	defer session.Close()
	if !restored {
		t.Fatal("復元可能な画面を確認しなかった")
	}
}
