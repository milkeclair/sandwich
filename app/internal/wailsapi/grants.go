package wailsapi

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

type selection struct {
	Seq    int
	Action string
	Device struct {
		Self     pairing.Device
		Selected []pairing.Device
	}
}

// Grants は現地の通常画面からの操作だけを呼び出し側で確認してから使用する。
func (d *Devices) Grants(raw string, allowed bool) string {
	var req selection
	if len(raw) > 55000 || json.Unmarshal([]byte(raw), &req) != nil {
		return nullReply
	}

	reply := result{Seq: req.Seq}
	reply.Failed = !allowed || d.grants(req, &reply) != nil
	payload, _ := json.Marshal(reply)

	return string(payload)
}

func (d *Devices) grants(req selection, reply *result) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if err := d.load(context.Background(), existingOnly); err != nil || d.profile.store.DB == nil {
		return pairing.ErrKey
	}

	ctx, cancel := context.WithTimeout(context.Background(), storeTimeout)
	defer cancel()
	reply.Self = authentication.Identity(d.profile.key)

	switch req.Action {
	case "recovery-list":
		enabled, err := d.profile.store.Receiver(ctx, d.profile.sealed)
		if err != nil || !enabled {
			return pairing.ErrKey
		}

		entries, err := d.profile.store.List(ctx)
		if err != nil {
			return err
		}

		reply.Devices = slices.DeleteFunc(entries, func(entry pairing.Entry) bool {
			return !entry.Automatic || !entry.Bound()
		})

		return nil
	case "recovery-save":
		if req.Device.Self != reply.Self || req.Device.Selected == nil {
			return pairing.ErrKey
		}

		return d.profile.store.SetRecovery(ctx, d.profile.sealed, req.Device.Selected)
	default:
		return pairing.ErrKey
	}
}
