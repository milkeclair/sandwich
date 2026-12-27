package wailsapi

import (
	"context"
	"encoding/json"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

const actionNickname = "nickname"

// Nickname は画面より先に始まる受付でも、現在の仲介先の端末名を使う。
func (d *Devices) Nickname(ctx context.Context) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	return d.nickname(ctx, nil)
}

func (d *Devices) nickname(ctx context.Context, name *string) (string, error) {
	if name != nil {
		if err := d.load(ctx, allowCreate); err != nil {
			return "", err
		}

		return d.profile.store.SaveNickname(ctx, *name)
	}

	if err := d.load(ctx, existingOnly); err != nil || d.profile.store.DB == nil {
		return "", err
	}

	return d.profile.store.Nickname(ctx)
}

func (d *Devices) nameReply(seq int, value *string) string {
	ctx, cancel := context.WithTimeout(context.Background(), storeTimeout)
	defer cancel()
	name, err := d.nickname(ctx, value)
	payload, _ := json.Marshal(result{Seq: seq, Nickname: name, Failed: err != nil})

	return string(payload)
}

// 同じ所有者の既存端末にも、次の接続を待たずに表示名を反映する。
func (d *Devices) labels(ctx context.Context, owned []signaling.Owned) error {
	entries, err := d.profile.store.List(ctx)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		for _, other := range owned {
			if entry.ID == other.ID && entry.Key == other.Key && entry.Name != other.Name && entry.Bound() {
				if err := d.profile.store.SavePeerName(ctx, pairing.Label{Device: entry.Device, Name: other.Name}); err != nil {
					return err
				}
			}
		}
	}

	return nil
}
