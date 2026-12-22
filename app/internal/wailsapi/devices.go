package wailsapi

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/db"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/keystore"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/session"
)

// Devices は接続中の登録変更を制限する画面側の窓口です。
type Devices struct {
	comparison  comparison
	recovery    session.Recovery
	mu          sync.Mutex
	origin      string
	tickets     keystore.Tickets
	sealed      []byte
	store       pairing.Store
	key         ed25519.PrivateKey
	closed      bool
	reservation *os.File
	handoff     bool
	marker      string
}

const (
	privateDir   = 0o700
	storeTimeout = 15 * time.Second
)

// NewDevices は接続先ごとに登録先を分離します。
func NewDevices(origin string) *Devices {
	return &Devices{origin: origin, handoff: os.Getenv("SANDWICH_RESTART") == "1"}
}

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

	if d.reservation != nil {
		_ = d.reservation.Close()
		d.reservation = nil
	}
}

func (d *Devices) open() error {
	return d.load(true)
}

func (d *Devices) load(allowCreate bool) error {
	if d.closed {
		return keystore.ErrLocked
	}

	if d.store.DB != nil {
		return nil
	}

	path, err := devicePath(d.origin)
	if err != nil {
		return err
	}

	create, err := missing(path)
	if err != nil || (create && !allowCreate) {
		return err
	}

	dir := filepath.Dir(path)
	open := db.OpenExisting

	if create {
		if err = os.MkdirAll(dir, privateDir); err != nil {
			return err
		}

		open = db.Open
	}

	key, err := keystore.Load(dir, create)
	if err != nil {
		return err
	}

	// OSの鍵利用確認にかかる時間をDBの制限時間に含めない。
	ctx, cancel := context.WithTimeout(context.Background(), storeTimeout)
	defer cancel()

	conn, err := open(ctx, path)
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

// Handle は画面に返す結果と、許可が確定した場合だけ開始する接続のIDを返す。
func (d *Devices) Handle(raw string, busy bool) (string, string) {
	d.mu.Lock()
	defer d.mu.Unlock()

	var req request
	if len(raw) > 55000 || json.Unmarshal([]byte(raw), &req) != nil {
		return nullReply, ""
	}

	reply := result{Seq: req.Seq}
	err := d.open()
	ctx, cancel := context.WithTimeout(context.Background(), storeTimeout)
	defer cancel()

	if err == nil {
		switch req.Action {
		case actionAccept, actionCompare, actionChecked:
			err = pairing.ErrKey
		default:
			err = d.dispatch(ctx, req, &reply, busy)
		}
	}

	reply.Failed = err != nil

	payload, _ := json.Marshal(reply)
	if err == nil && req.Action == actionConsent && reply.Ready {
		return string(payload), req.Exchange.Local
	}

	return string(payload), ""
}

func (d *Devices) dispatch(ctx context.Context, req request, reply *result, busy bool) error {
	var err error
	reply.Self = authentication.Identity(d.key)

	switch req.Action {
	case "begin", "list":
		// 画面の起動前に自動許可した端末の再接続先を、初期表示で消さない。
		if req.Action == "begin" && !d.comparison.started {
			d.recovery.Reset(req.Device, req.Exchange.Local)
		}

		reply.Devices, err = d.store.List(ctx)
	case "invite", actionAccept, actionCompare, "matched", actionChecked, actionConsent, "discard":
		err = d.compare(ctx, req, reply)
	case "seal":
		if !d.comparison.viewer || req.Description.Type != "answer" || !d.comparison.verified || !d.comparison.permits(req) {
			return pairing.ErrKey
		}

		reply.Signature, err = req.Description.Seal(authentication.Desktop, d.origin, d.key, req.Device)
	case "verify":
		if !d.comparison.viewer || req.Description.Type != offerType || !d.comparison.permits(req) {
			return pairing.ErrKey
		}

		err = req.Description.Verify(authentication.Desktop, d.origin, reply.Self, req.Device)
		d.comparison.verified = err == nil
	case "sign":
		if !strings.HasPrefix(req.Challenge, "viewer/") {
			return pairing.ErrKey
		}

		reply.Signature, err = authentication.Sign(d.key, d.origin, req.Challenge)
	case "known", "retry":
		return d.lookup(ctx, req, reply)
	case "auto", "confirm":
		if busy {
			return pairing.ErrKey
		}

		err = d.store.SetApproval(ctx, req.Device, req.Action == "auto")
	case "register", "video":
		return d.viewerSettings(ctx, req, reply)
	case "revoke":
		err = d.store.Revoke(ctx, req.Device)
	default:
		err = pairing.ErrKey
	}

	return err
}

func (d *Devices) lookup(ctx context.Context, req request, reply *result) error {
	known, err := d.store.Known(ctx, req.Device)
	if err != nil || !known {
		return err
	}

	reply.Known = true
	if req.Action == "retry" {
		reply.Retry = d.recovery.Next(req.Device, req.Exchange.Local, req.Exchange.Reason)
	} else {
		reply.Automatic, err = d.store.Automatic(ctx, req.Device)
	}

	return err
}
