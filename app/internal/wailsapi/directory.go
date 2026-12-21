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
func (d *Devices) Directory(raw string, busy bool) string {
	var req management
	if json.Unmarshal([]byte(raw), &req) != nil {
		return "null"
	}
	res := result{Seq: req.Seq}
	res.Failed = d.manage(req, &res, busy) != nil
	data, _ := json.Marshal(res)
	return string(data)
}

func (d *Devices) manage(req management, res *result, busy bool) error {
	if busy || (req.Action != "owned" && req.Action != "disable" && req.Action != "enroll") || (req.Action == "disable") != (req.Device != (signaling.Owned{})) {
		return signaling.ErrAccess
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.open(); err != nil {
		return err
	}
	ticket, err := (keystore.Tickets{Dir: d.dir, Key: d.key}).Read()
	if err != nil {
		return err
	}
	res.Self = authentication.Identity(d.key)
	directory := signaling.Directory{Origin: d.origin, Key: d.key, Ticket: ticket}
	ctx, cancel := context.WithTimeout(context.Background(), storeTimeout)
	defer cancel()
	if req.Action == "enroll" {
		return directory.Enroll(ctx)
	}
	res.Owned, err = directory.Manage(ctx, req.Device)
	return err
}
