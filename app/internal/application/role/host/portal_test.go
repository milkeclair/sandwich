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

type request struct {
	sender dbus.Sender
	opts   options
}

func (s screenCast) reply(call request, values options) (dbus.ObjectPath, *dbus.Error) {
	owner := strings.ReplaceAll(strings.TrimPrefix(string(call.sender), ":"), ".", "_")

	token, ok := call.opts["handle_token"].Value().(string)
	if !ok || token == "" {
		return "", &dbus.ErrMsgInvalidArg
	}

	location := dbus.ObjectPath(path + "/request/" + owner + "/" + token)
	if err := s.bus.Emit(location, "org.freedesktop.portal.Request.Response", uint32(0), values); err != nil {
		return "", dbus.MakeFailedError(err)
	}

	return location, nil
}

func (s screenCast) CreateSession(sender dbus.Sender, opts options) (dbus.ObjectPath, *dbus.Error) {
	return s.reply(request{sender: sender, opts: opts}, options{"session_handle": dbus.MakeVariant(path + "/session/test")})
}

func (s screenCast) SelectSources(sender dbus.Sender, _ dbus.ObjectPath, opts options) (dbus.ObjectPath, *dbus.Error) {
	return s.reply(request{sender: sender, opts: opts}, options{})
}

func (s screenCast) Start(sender dbus.Sender, _ dbus.ObjectPath, _ string, opts options) (dbus.ObjectPath, *dbus.Error) {
	const keyboardPointer = uint32(3)
	type stream struct {
		ID    uint32
		Props options
	}
	streams := []stream{{ID: 125, Props: options{"source_type": dbus.MakeVariant(uint32(1)), "size": dbus.MakeVariant(struct{ Width, Height int32 }{1280, 800}), "mapping_id": dbus.MakeVariant("Virtual-1")}}}

	return s.reply(request{sender: sender, opts: opts}, options{"streams": dbus.MakeVariant(streams), "devices": dbus.MakeVariant(keyboardPointer)})
}

func (s screenCast) OpenRemote(_ dbus.ObjectPath, _ options) (dbus.UnixFD, *dbus.Error) {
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
	if err = bus.ExportWithMap(portal, map[string]string{"OpenRemote": "OpenPipeWireRemote"}, path, "org.freedesktop.portal.ScreenCast"); err != nil {
		t.Fatal(err)
	}

	if err = bus.Export(portal, path, "org.freedesktop.DBus.Properties"); err != nil {
		t.Fatal(err)
	}

	return portal
}

func TestUnavailableLogin(t *testing.T) {
	startCast(t)
	t.Setenv("XDG_SESSION_ID", "1")
	t.Setenv("DBUS_SYSTEM_BUS_ADDRESS", "unix:path="+filepath.Join(t.TempDir(), "unavailable"))

	screen := desktop{local: testID, restore: func(context.Context, string) (portal.Selection, error) {
		t.Error("ログイン状態を確認できないまま復元情報を取り出した")

		return portal.Selection{}, context.Canceled
	}}
	if screen.open(t.Context()) == "" {
		screen.close()
		t.Fatal("共有を開始した")
	}
}

func TestCaptureOrder(t *testing.T) {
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

func TestActiveLogin(t *testing.T) {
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

// テスト側のD-Bus公開名が違うだけでも、承認前に開かない検査は通ってしまう。
func TestCaptureRequest(t *testing.T) {
	cast := startCast(t)

	session, reason := portal.Open(t.Context(), portal.Resume{Local: testID, Allowed: func() bool { return true }})
	if session == nil {
		t.Fatal(reason)
	}

	defer session.Close()

	screens := session.Screens()
	if len(screens) == 0 {
		t.Fatal("選択した画面がありません")
	}

	session.ReadFrame(t.Context(), screens[0])

	select {
	case <-cast.opened:
	default:
		t.Fatal("画面取得の要求がテスト用ポータルに届いていません")
	}
}
