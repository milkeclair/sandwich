package wailsapi

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/db"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/keystore"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

type Devices struct {
	mu     sync.Mutex
	origin string
	store  pairing.Store
	key    ed25519.PrivateKey
	closed bool
}
type request struct {
	Seq       int            `json:"seq"`
	Action    string         `json:"action"`
	Challenge string         `json:"challenge"`
	Device    pairing.Device `json:"device"`
}
type result struct {
	Automatic bool            `json:"automatic"`
	Seq       int             `json:"seq"`
	Failed    bool            `json:"failed"`
	Self      pairing.Device  `json:"self"`
	Devices   []pairing.Entry `json:"devices"`
	Signature string          `json:"signature"`
	Known     bool            `json:"known"`
}

func NewDevices(origin string) *Devices { return &Devices{origin: origin} }
func (d *Devices) Close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.closed = true
	if d.store.DB != nil {
		d.store.DB.Close()
	}
	clear(d.key)
}
func (d *Devices) open(ctx context.Context) error {
	if d.closed {
		return keystore.ErrLocked
	}
	if d.store.DB != nil {
		return nil
	}
	root, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	scope := sha256.Sum256([]byte(d.origin))
	dir := filepath.Join(root, "sandwich", fmt.Sprintf("%x", scope[:16]))
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	key, err := keystore.Load(dir)
	if err != nil {
		return err
	}
	conn, err := db.Open(ctx, filepath.Join(dir, "devices.db"))
	if err != nil {
		clear(key)
		return err
	}
	d.store = pairing.Store{DB: conn}
	d.key = key
	return nil
}
func (d *Devices) Handle(raw string, busy bool) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	var q request
	if len(raw) > 1024 || json.Unmarshal([]byte(raw), &q) != nil {
		return "null"
	}
	r := result{Seq: q.Seq}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	err := d.open(ctx)
	if err == nil {
		r.Self = authentication.Identity(d.key)
		switch q.Action {
		case "list":
			r.Devices, err = d.store.List(ctx)
		case "sign":
			r.Signature, err = authentication.Sign(d.key, d.origin, q.Challenge)
		case "known":
			r.Known, err = d.store.Known(ctx, q.Device)
			if err == nil && r.Known {
				r.Automatic, err = d.store.Automatic(ctx, q.Device)
			}
		case "auto", "confirm":
			if busy {
				err = pairing.ErrKey
				break
			}
			err = d.store.SetApproval(ctx, q.Device, q.Action == "auto")
		case "register":
			err = d.store.Register(ctx, q.Device)
		case "revoke":
			err = d.store.Revoke(ctx, q.Device)
		default:
			err = pairing.ErrKey
		}
	}
	r.Failed = err != nil
	data, _ := json.Marshal(r)
	return string(data)
}
