package wailsapi

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/keystore"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/session"
)

// Devices は接続中の登録変更を制限する画面側の窓口です。
type Devices struct {
	mu         sync.Mutex
	closed     bool
	profile    profile
	ownership  ownership
	connection connection
}

type profile struct {
	origin  string
	tickets keystore.Tickets
	sealed  []byte
	store   pairing.Store
	key     ed25519.PrivateKey
}

type ownership struct {
	reservation *os.File
	handoff     bool
	marker      string
}

type connection struct {
	comparison comparison
	recovery   session.Recovery
}

const (
	privateDir   = 0o700
	storeTimeout = 15 * time.Second
)

// NewDevices は接続先ごとに登録先を分離します。
func NewDevices(origin string) *Devices {
	return &Devices{profile: profile{origin: origin}, ownership: ownership{handoff: os.Getenv("SANDWICH_RESTART") == "1"}}
}

// Close はデータベースを閉じて端末鍵を消去します。
func (d *Devices) Close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.closed = true

	d.connection.comparison = comparison{}
	if d.profile.store.DB != nil {
		_ = d.profile.store.DB.Close()
	}

	clear(d.profile.key)
	clear(d.profile.tickets.Key)

	if d.ownership.reservation != nil {
		_ = d.ownership.reservation.Close()
		d.ownership.reservation = nil
	}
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
	reply.Self = authentication.Identity(d.profile.key)

	switch req.Action {
	case "begin", "list":
		// 画面の起動前に自動許可した端末の再接続先を、初期表示で消さない。
		if req.Action == "begin" && !d.connection.comparison.progress.started {
			d.connection.recovery.Reset(req.Device, req.Exchange.Local)
		}

		reply.Devices, err = d.profile.store.List(ctx)
	case "invite", actionAccept, actionCompare, "matched", actionChecked, actionConsent, "discard":
		err = d.compare(ctx, req, reply)
	case "seal":
		if !d.connection.comparison.side.viewer || req.Description.Type != "answer" || !d.connection.comparison.proof.verified || !d.connection.comparison.permits(req) {
			return pairing.ErrKey
		}

		reply.Signature, err = req.Description.Seal(authentication.Desktop, d.profile.origin, d.profile.key, req.Device)
	case "verify":
		if !d.connection.comparison.side.viewer || req.Description.Type != offerType || !d.connection.comparison.permits(req) {
			return pairing.ErrKey
		}

		err = req.Description.Verify(authentication.Desktop, d.profile.origin, reply.Self, req.Device)
		d.connection.comparison.proof.verified = err == nil
	case "sign":
		if !strings.HasPrefix(req.Challenge, "viewer/") {
			return pairing.ErrKey
		}

		reply.Signature, err = authentication.Sign(d.profile.key, d.profile.origin, req.Challenge)
	case "known", "retry":
		return d.lookup(ctx, req, reply)
	case "auto", "confirm":
		if busy {
			return pairing.ErrKey
		}

		err = d.profile.store.SetApproval(ctx, pairing.Approval{Device: req.Device, Automatic: req.Action == "auto"})
	case "register", "video":
		return d.viewerSettings(ctx, req, reply)
	case "revoke":
		err = d.profile.store.Revoke(ctx, req.Device)
	default:
		err = pairing.ErrKey
	}

	return err
}

func (d *Devices) lookup(ctx context.Context, req request, reply *result) error {
	known, err := d.profile.store.Known(ctx, req.Device)
	if err != nil || !known {
		return err
	}

	reply.Known = true
	if req.Action == "retry" {
		reply.Retry = d.connection.recovery.Next(req.Device, req.Exchange.Local, req.Exchange.Reason)
	} else {
		reply.Automatic, err = d.profile.store.Automatic(ctx, req.Device)
	}

	return err
}
