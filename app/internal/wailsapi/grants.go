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

	if allowed {
		var err error
		reply.Self, reply.Devices, err = req.grants(d)
		reply.Failed = err != nil
	} else {
		reply.Failed = true
	}

	payload, _ := json.Marshal(reply)

	return string(payload)
}

func (req selection) grants(devices *Devices) (pairing.Device, []pairing.Entry, error) {
	devices.mu.Lock()
	defer devices.mu.Unlock()

	if err := devices.load(context.Background(), existingOnly); err != nil || devices.profile.store.DB == nil {
		return pairing.Device{}, nil, pairing.ErrKey
	}

	ctx, cancel := context.WithTimeout(context.Background(), storeTimeout)
	defer cancel()
	self := authentication.Identity(devices.profile.key)

	switch req.Action {
	case "recovery-list":
		entries, err := devices.listGrants(ctx)

		return self, entries, err
	case "recovery-save":
		if req.Device.Self != self || req.Device.Selected == nil {
			return self, nil, pairing.ErrKey
		}

		return self, nil, devices.profile.store.SetRecovery(ctx, devices.profile.sealed, req.Device.Selected)
	default:
		return self, nil, pairing.ErrKey
	}
}

func (d *Devices) listGrants(ctx context.Context) ([]pairing.Entry, error) {
	enabled, err := d.profile.store.Receiver(ctx, d.profile.sealed)
	if err != nil || !enabled {
		return nil, pairing.ErrKey
	}

	entries, err := d.profile.store.List(ctx)
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(entries, func(entry pairing.Entry) bool {
		return !entry.Automatic || !entry.Bound()
	}), nil
}
