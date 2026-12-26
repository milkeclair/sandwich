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

type grantReply struct {
	result
	Notice string `json:"notice,omitempty"`
}

// Grants は現地の通常画面からの操作だけを呼び出し側で確認してから使用する。
func (d *Devices) Grants(raw string, allowed bool) string {
	var req selection
	if len(raw) > 55000 || json.Unmarshal([]byte(raw), &req) != nil {
		return nullReply
	}

	var reply grantReply
	reply.Seq = req.Seq

	if allowed {
		var err error
		reply.Self, reply.Devices, err = req.grants(d)
		reply.Failed = err != nil

		// 受付の準備が整っていなくても、保存済みの許可を取り消せるようにする。
		if err == nil && req.Action == "recovery-list" {
			reply.Notice = recoveryNotice()
		}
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
		previous := devices.ownership.grants
		devices.ownership.grants = nil

		if previous == nil || req.Device.Self != self || req.Device.Selected == nil {
			return self, nil, pairing.ErrKey
		}

		change := pairing.Grants{Sealed: devices.profile.sealed, Previous: previous, Selected: req.Device.Selected}

		return self, nil, devices.profile.store.SetRecovery(ctx, change)
	default:
		return self, nil, pairing.ErrKey
	}
}

func (d *Devices) listGrants(ctx context.Context) ([]pairing.Entry, error) {
	d.ownership.grants = nil

	enabled, err := d.profile.store.Receiver(ctx, d.profile.sealed)
	if err != nil || !enabled {
		return nil, pairing.ErrKey
	}

	entries, err := d.profile.store.List(ctx)
	if err != nil {
		return nil, err
	}

	d.ownership.grants = pairing.Granted(entries)

	return slices.DeleteFunc(entries, func(entry pairing.Entry) bool {
		return !entry.Automatic || !entry.Bound()
	}), nil
}
