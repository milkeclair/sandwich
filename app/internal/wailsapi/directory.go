package wailsapi

import (
	"context"
	"encoding/json"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/keystore"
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
		return "null"
	}

	res := result{Seq: req.Seq}
	if busy || (req.enrolling() && (claim == nil || !claim(req.Action))) {
		res.Failed = true
	} else {
		res.Failed = d.manage(req, &res) != nil
	}

	data, _ := json.Marshal(res)

	return string(data)
}

func (d *Devices) manage(req management, res *result) error {
	if !req.valid() {
		return signaling.ErrAccess
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	if err := d.open(); err != nil {
		return err
	}

	ticket, err := d.tickets.Read()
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

	res.Self = authentication.Identity(d.key)

	directory := signaling.Directory{Origin: d.origin, Key: d.key, Ticket: ticket}
	if req.Action == "enroll-host" {
		if err := directory.EnrollHost(ctx); err != nil {
			return err
		}

		return d.store.SetReceiver(ctx, d.sealed, true)
	}

	if req.Action == "enroll" {
		return directory.Enroll(ctx)
	}

	if req.Action == "enable-host" || req.Action == "disable-host" {
		enabled := req.Action == "enable-host"
		if err := directory.SetReceiver(ctx, req.Device, enabled); err != nil {
			return err
		}

		return d.store.SetReceiver(ctx, d.sealed, enabled)
	}

	res.Owned, err = directory.Manage(ctx, req.Device)
	if err == nil && req.Action == "owned" {
		// 変更応答だけが失われた場合は、本人確認後の一覧で保存状態を直す。
		for _, entry := range res.Owned {
			if entry.Device == res.Self {
				return d.store.SetReceiver(ctx, d.sealed, entry.Receiver)
			}
		}
	}

	return err
}

func (req management) enrolling() bool {
	return req.Action == "enroll" || req.Action == "enroll-host"
}

func (req management) valid() bool {
	switch req.Action {
	case "owned", "enroll", "enroll-host":
		return req.Device == (signaling.Owned{})
	case "disable", "enable-host", "disable-host":
		return req.Device != (signaling.Owned{})
	default:
		return false
	}
}
