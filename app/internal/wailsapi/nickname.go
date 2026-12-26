package wailsapi

import (
	"context"
	"encoding/json"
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
