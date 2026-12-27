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

type DirectoryAccess struct {
	Busy  bool
	Claim func(string) bool
}

// Directory は接続相手の登録と所有端末の失効を分ける。
func (d *Devices) Directory(raw string, access DirectoryAccess) string {
	var req management
	if json.Unmarshal([]byte(raw), &req) != nil {
		return nullReply
	}

	reply := result{Seq: req.Seq}
	if access.Busy || (req.enrolling() && (access.Claim == nil || !access.Claim(req.Action))) {
		reply.Failed = true
	} else {
		reply.Failed = req.manage(d, &reply) != nil
	}

	payload, _ := json.Marshal(reply)

	return string(payload)
}

func (req management) manage(devices *Devices, reply *result) error {
	if !req.valid() {
		return signaling.ErrAccess
	}

	devices.mu.Lock()
	defer devices.mu.Unlock()

	if err := devices.open(); err != nil {
		return err
	}

	ticket, err := signaling.Stored(devices.profile.origin, devices.profile.tickets)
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
		if err = devices.rotate(ctx); err != nil {
			return err
		}
	}

	reply.Self = authentication.Identity(devices.profile.key)

	directory := signaling.Directory{Origin: devices.profile.origin, Key: devices.profile.key, Ticket: ticket}

	return devices.updateDirectory(ctx, directoryChange{req: req, reply: reply, directory: directory})
}

type directoryChange struct {
	req       management
	reply     *result
	directory signaling.Directory
}

func (d *Devices) updateDirectory(ctx context.Context, change directoryChange) error {
	req, reply, directory := change.req, change.reply, change.directory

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

	var err error

	reply.Owned, err = directory.Manage(ctx, req.Device)
	if err == nil && req.Action == "names" {
		return d.labels(ctx, reply.Owned)
	}

	if err != nil || req.Action != "owned" {
		return err
	}

	return d.syncReceiver(ctx, reply.Owned)
}

func (d *Devices) syncReceiver(ctx context.Context, owned []signaling.Owned) error {
	self := authentication.Identity(d.profile.key)

	// 変更応答だけが失われた場合は、本人確認後の一覧で保存状態を直す。
	for _, entry := range owned {
		if entry.Device == self {
			return d.profile.store.SetReceiver(ctx, pairing.Reception{Sealed: d.profile.sealed, Enabled: entry.Receiver})
		}
	}

	return nil
}

func (req management) enrolling() bool {
	return req.Action == actionEnroll || req.Action == actionEnrollHost
}

func (req management) valid() bool {
	switch req.Action {
	case "names", "owned", actionEnroll, actionEnrollHost:
		return req.Device == (signaling.Owned{})
	case "disable", actionEnableHost, "disable-host":
		return req.Device != (signaling.Owned{})
	default:
		return false
	}
}
