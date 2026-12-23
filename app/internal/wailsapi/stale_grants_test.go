package wailsapi

import (
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func reviewGrants(t *testing.T, host *Devices) {
	t.Helper()

	reply := grantRequest(t, grantCase{host: host, selection: selection{Action: "recovery-list"}, allowed: true})
	if reply.Failed {
		t.Fatal("許可の一覧を取得できません")
	}
}

func TestStaleGrants(t *testing.T) {
	host, req := grantHost(t)
	ctx := t.Context()

	store := host.profile.store
	if err := store.SetRecovery(ctx, pairing.Grants{Sealed: host.profile.sealed, Previous: nil, Selected: req.Device.Selected}); err != nil {
		t.Fatal(err)
	}

	list := grantRequest(t, grantCase{host: host, selection: selection{Action: "recovery-list"}, allowed: true})
	if list.Failed || len(list.Devices) != 1 || !list.Devices[0].Recovery {
		t.Fatal("許可済みの一覧を取得できません")
	}

	if err := store.SetRecovery(ctx, pairing.Grants{Sealed: host.profile.sealed, Previous: req.Device.Selected, Selected: nil}); err != nil {
		t.Fatal(err)
	}

	req.Device.Selected = []pairing.Device{list.Devices[0].Device}
	grantRequest(t, grantCase{host: host, selection: req, allowed: true})

	if ok, err := store.Recovery(ctx, host.profile.sealed, req.Device.Selected[0]); err != nil || ok {
		t.Fatal("古い一覧の保存で取り消した復旧許可が復活しました", err)
	}
}

func TestRepeatedSave(t *testing.T) {
	host, req := grantHost(t)
	if grantRequest(t, grantCase{host: host, selection: req, allowed: true}).Failed {
		t.Fatal("最初の保存に失敗しました")
	}

	if !grantRequest(t, grantCase{host: host, selection: req, allowed: true}).Failed {
		t.Fatal("同じ一覧で2回保存できました")
	}
}

func TestReopenGrants(t *testing.T) {
	host, req := grantHost(t)
	if grantRequest(t, grantCase{host: host, selection: req, allowed: true}).Failed {
		t.Fatal("最初の保存に失敗しました")
	}

	reviewGrants(t, host)

	if grantRequest(t, grantCase{host: host, selection: req, allowed: true}).Failed {
		t.Fatal("一覧を開き直しても保存できません")
	}
}
