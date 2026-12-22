package wailsapi

import (
	"context"
	"encoding/json"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/keystore"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

type management struct {
	Action string
	Seq    int
	Device signaling.Owned
}

// Directory は接続相手の登録と所有端末の失効を分ける。
func (d *Devices) Directory(raw string, busy bool, claim func(string) bool) string {
	var req management
	if json.Unmarshal([]byte(raw), &req) != nil {
		return nullReply
	}

	reply := result{Seq: req.Seq}
	if busy || (req.enrolling() && (claim == nil || !claim(req.Action))) {
		reply.Failed = true
	} else {
		reply.Failed = d.manage(req, &reply) != nil
	}

	payload, _ := json.Marshal(reply)

	return string(payload)
}

func (d *Devices) manage(req management, reply *result) error {
	if !req.valid() {
		return signaling.ErrAccess
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	if err := d.open(); err != nil {
		return err
	}

	ticket, err := d.profile.tickets.Read()
	if err != nil {
		return err
	}

	if ticket == "" {
		return keystore.ErrLocked
	}

	ctx, cancel := context.WithTimeout(context.Background(), storeTimeout)
	defer cancel()

	if req.enrolling() {
		// 応答が届かなくても、次回は仲介先に送った鍵で登録状態を確認できるようにする。
		if err = d.rotate(ctx); err != nil {
			return err
		}
	}

	reply.Self = authentication.Identity(d.profile.key)

	directory := signaling.Directory{Origin: d.profile.origin, Key: d.profile.key, Ticket: ticket}
	if req.Action == actionEnrollHost {
		if err := directory.EnrollHost(ctx); err != nil {
			return err
		}

		return d.profile.store.SetReceiver(ctx, pairing.Reception{Sealed: d.profile.sealed, Enabled: true})
	}

	if req.Action == actionEnroll {
		return directory.Enroll(ctx)
	}

	if req.Action == actionEnableHost || req.Action == "disable-host" {
		enabled := req.Action == actionEnableHost
		if err := directory.SetReceiver(ctx, req.Device, enabled); err != nil {
			return err
		}

		return d.profile.store.SetReceiver(ctx, pairing.Reception{Sealed: d.profile.sealed, Enabled: enabled})
	}

	reply.Owned, err = directory.Manage(ctx, req.Device)
	if err == nil && req.Action == "owned" {
		// 変更応答だけが失われた場合は、本人確認後の一覧で保存状態を直す。
		for _, entry := range reply.Owned {
			if entry.Device == reply.Self {
				return d.profile.store.SetReceiver(ctx, pairing.Reception{Sealed: d.profile.sealed, Enabled: entry.Receiver})
			}
		}
	}

	return err
}

func (req management) enrolling() bool {
	return req.Action == actionEnroll || req.Action == actionEnrollHost
}

func (req management) valid() bool {
	switch req.Action {
	case "owned", actionEnroll, actionEnrollHost:
		return req.Device == (signaling.Owned{})
	case "disable", actionEnableHost, "disable-host":
		return req.Device != (signaling.Owned{})
	default:
		return false
	}
}
