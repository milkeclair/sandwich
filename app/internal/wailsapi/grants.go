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
		return "null"
	}

	res := result{Seq: req.Seq}
	res.Failed = !allowed || d.grants(req, &res) != nil
	data, _ := json.Marshal(res)

	return string(data)
}

func (d *Devices) grants(req selection, res *result) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if err := d.load(false); err != nil || d.store.DB == nil {
		return pairing.ErrKey
	}

	ctx, cancel := context.WithTimeout(context.Background(), storeTimeout)
	defer cancel()
	res.Self = authentication.Identity(d.key)

	switch req.Action {
	case "recovery-list":
		enabled, err := d.store.Receiver(ctx, d.sealed)
		if err != nil || !enabled {
			return pairing.ErrKey
		}

		entries, err := d.store.List(ctx)
		if err != nil {
			return err
		}

		res.Devices = slices.DeleteFunc(entries, func(entry pairing.Entry) bool {
			return !entry.Automatic || !entry.Bound()
		})

		return nil
	case "recovery-save":
		if req.Device.Self != res.Self || req.Device.Selected == nil {
			return pairing.ErrKey
		}

		return d.store.SetRecovery(ctx, d.sealed, req.Device.Selected)
	default:
		return pairing.ErrKey
	}
}
