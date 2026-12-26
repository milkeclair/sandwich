package wailsapi

import (
	"encoding/json"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

type grantCase struct {
	host      *Devices
	selection selection
	allowed   bool
}

func grantRequest(t *testing.T, input grantCase) grantReply {
	t.Helper()
	host, req, allowed := input.host, input.selection, input.allowed

	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}

	var reply grantReply
	if err := json.Unmarshal([]byte(host.Grants(string(raw), allowed)), &reply); err != nil || reply.Seq != req.Seq {
		t.Fatal("選択操作の応答を確認できません", err)
	}

	return reply
}

func grantHost(t *testing.T) (*Devices, selection) {
	t.Helper()

	host, viewer := registeredHost(t.Context(), hostSetup{test: t, automatic: true})
	if err := host.profile.store.SetReceiver(t.Context(), pairing.Reception{Sealed: host.profile.sealed, Enabled: true}); err != nil {
		t.Fatal(err)
	}

	peer := authentication.Identity(viewer)
	peer.Binding = testBinding
	req := selection{Seq: 1, Action: "recovery-save"}
	req.Device.Self = authentication.Identity(host.profile.key)
	req.Device.Selected = []pairing.Device{peer}

	reviewGrants(t, host)

	return host, req
}

func TestSaveGrants(t *testing.T) {
	host, req := grantHost(t)
	if grantRequest(t, grantCase{host: host, selection: req, allowed: true}).Failed {
		t.Fatal("復旧許可を保存できません")
	}

	reply := grantRequest(t, grantCase{host: host, selection: selection{Seq: 2, Action: "recovery-list"}, allowed: true})
	if reply.Failed || len(reply.Devices) != 1 || !reply.Devices[0].Recovery || reply.Devices[0].Device != req.Device.Selected[0] {
		t.Fatal("選択した端末が復元されません")
	}
}

func TestClearGrants(t *testing.T) {
	host, req := grantHost(t)
	if grantRequest(t, grantCase{host: host, selection: req, allowed: true}).Failed {
		t.Fatal("復旧許可を保存できません")
	}

	reviewGrants(t, host)

	req.Device.Selected = []pairing.Device{}
	if grantRequest(t, grantCase{host: host, selection: req, allowed: true}).Failed {
		t.Fatal("全件解除できません")
	}

	reply := grantRequest(t, grantCase{host: host, selection: selection{Action: "recovery-list"}, allowed: true})
	if reply.Failed || len(reply.Devices) != 1 || reply.Devices[0].Recovery {
		t.Fatal("通常の自動許可だけ残せません")
	}
}

func TestMissingSelection(t *testing.T) {
	host, req := grantHost(t)

	req.Device.Selected = nil
	if !grantRequest(t, grantCase{host: host, selection: req, allowed: true}).Failed {
		t.Fatal("選択欄のない要求を全件解除として扱いました")
	}
}

func TestGrantsBlocked(t *testing.T) {
	host, req := grantHost(t)
	if !grantRequest(t, grantCase{host: host, selection: req, allowed: false}).Failed {
		t.Fatal("操作を許可していない状態で保存できました")
	}
}

func TestGrantsStaleHost(t *testing.T) {
	host, req := grantHost(t)

	req.Device.Self = req.Device.Selected[0]
	if !grantRequest(t, grantCase{host: host, selection: req, allowed: true}).Failed {
		t.Fatal("別の受信端末の一覧で保存できました")
	}
}

func TestGrantsManual(t *testing.T) {
	host, req := grantHost(t)
	if err := host.profile.store.SetApproval(t.Context(), pairing.Approval{Device: req.Device.Selected[0], Automatic: false}); err != nil {
		t.Fatal(err)
	}

	reply := grantRequest(t, grantCase{host: host, selection: selection{Action: "recovery-list"}, allowed: true})
	if reply.Failed || len(reply.Devices) != 0 {
		t.Fatal("毎回確認する端末が候補に残っています")
	}
}
