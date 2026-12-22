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

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"

	"github.com/milkeclair/sandwich/app/internal/application/session"
	"github.com/milkeclair/sandwich/app/internal/db"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/keystore"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

// Devices は接続中の登録変更を制限する画面側の窓口です。
type Devices struct {
	comparison comparison
	recovery   session.Recovery
	mu         sync.Mutex
	origin     string
	tickets    keystore.Tickets
	sealed     []byte
	store      pairing.Store
	key        ed25519.PrivateKey
	closed     bool
}
type request struct {
	Exchange    exchange                   `json:"exchange"`
	Description authentication.Description `json:"description"`
	Seq         int                        `json:"seq"`
	Action      string                     `json:"action"`
	Challenge   string                     `json:"challenge"`
	Device      pairing.Device             `json:"device"`
}
type result struct {
	Retry      *session.RetryPlan   `json:"retry,omitempty"`
	Owned      []signaling.Owned    `json:"owned,omitempty"`
	Proof      authentication.Proof `json:"proof"`
	Ready      bool                 `json:"ready"`
	Compare    bool                 `json:"compare"`
	Code       string               `json:"code"`
	Commitment string               `json:"commitment"`
	Automatic  bool                 `json:"automatic"`
	Seq        int                  `json:"seq"`
	Failed     bool                 `json:"failed"`
	Self       pairing.Device       `json:"self"`
	Devices    []pairing.Entry      `json:"devices"`
	Signature  string               `json:"signature"`
	Known      bool                 `json:"known"`
}

const (
	privateDir   = 0o700
	storeTimeout = 15 * time.Second
)

// NewDevices は接続先ごとに登録先を分離します。
func NewDevices(origin string) *Devices { return &Devices{origin: origin} }

// Close はデータベースを閉じて端末鍵を消去します。
func (d *Devices) Close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.closed = true
	d.comparison = comparison{}
	if d.store.DB != nil {
		_ = d.store.DB.Close()
	}
	clear(d.key)
	clear(d.tickets.Key)
}

func (d *Devices) open() error {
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
	if err = os.MkdirAll(dir, privateDir); err != nil {
		return err
	}
	key, err := keystore.Load(dir)
	if err != nil {
		return err
	}
	// OSの鍵利用確認にかかる時間をDBの制限時間に含めない。
	ctx, cancel := context.WithTimeout(context.Background(), storeTimeout)
	defer cancel()
	conn, err := db.Open(ctx, filepath.Join(dir, "devices.db"))
	if err != nil {
		clear(key)
		return err
	}
	store := pairing.Store{DB: conn}
	if err = d.restore(ctx, store, keystore.Tickets{Dir: dir, Key: key}); err != nil {
		clear(key)
		_ = conn.Close()
		return err
	}
	return nil
}

// Handle は画面からの要求に対応する結果だけをJSONで返します。
func (d *Devices) Handle(raw string, busy bool) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	var req request
	if len(raw) > 55000 || json.Unmarshal([]byte(raw), &req) != nil {
		return "null"
	}
	res := result{Seq: req.Seq}
	err := d.open()
	ctx, cancel := context.WithTimeout(context.Background(), storeTimeout)
	defer cancel()
	if err == nil {
		err = d.dispatch(ctx, req, &res, busy)
	}
	res.Failed = err != nil
	data, _ := json.Marshal(res)
	return string(data)
}

func (d *Devices) dispatch(ctx context.Context, req request, res *result, busy bool) error {
	var err error
	res.Self = authentication.Identity(d.key)
	switch req.Action {
	case "begin", "list":
		if req.Action == "begin" {
			d.recovery.Reset(req.Device)
		}
		res.Devices, err = d.store.List(ctx)
	case "invite", "accept", "reveal", "compare", "matched", "checked", "consent", "authorize", "discard":
		err = d.compare(ctx, req, res)
	case "seal":
		if !d.comparison.permits(req) {
			return pairing.ErrKey
		}
		res.Signature, err = req.Description.Seal(d.origin, d.key, req.Device)
	case "verify":
		if !d.comparison.permits(req) {
			return pairing.ErrKey
		}
		err = req.Description.Verify(d.origin, res.Self, req.Device)
		d.comparison.verified = err == nil
	case "sign":
		res.Signature, err = authentication.Sign(d.key, d.origin, req.Challenge)
	case "known", "retry":
		return d.lookup(ctx, req, res)
	case "auto", "confirm":
		if busy {
			return pairing.ErrKey
		}
		err = d.store.SetApproval(ctx, req.Device, req.Action == "auto")
	case "register":
		if !d.comparison.matches(req) || !d.comparison.verified {
			return pairing.ErrKey
		}
		err = d.store.Register(ctx, req.Device)
		if err == nil {
			d.recovery.Reset(req.Device)
		}
	case "revoke":
		err = d.store.Revoke(ctx, req.Device)
	default:
		err = pairing.ErrKey
	}

	return err
}

func (d *Devices) lookup(ctx context.Context, req request, res *result) error {
	known, err := d.store.Known(ctx, req.Device)
	if err != nil || !known {
		return err
	}
	res.Known = true
	if req.Action == "retry" {
		res.Retry = d.recovery.Next(req.Device, req.Exchange.Reason)
	} else {
		res.Automatic, err = d.store.Automatic(ctx, req.Device)
	}
	return err
}
