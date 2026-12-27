package wailsapi

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"os"
	"sync"
	"time"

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
	reception
	grants       []pairing.Device
	reservation  *os.File
	parallel     bool
	recoveryLock *os.File
	handoff      bool
	standby      bool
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

	if d.ownership.recoveryLock != nil {
		_ = d.ownership.recoveryLock.Close()
		d.ownership.recoveryLock = nil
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

	if req.Action == actionNickname {
		return d.nameReply(req.Seq, req.Nickname), ""
	}

	return d.handleDevice(req, busy)
}

func (d *Devices) handleDevice(req request, busy bool) (string, string) {
	reply := result{Seq: req.Seq}
	err := d.open()
	ctx, cancel := context.WithTimeout(context.Background(), storeTimeout)
	defer cancel()

	if err == nil {
		switch req.Action {
		case actionAccept, actionCompare, actionChecked:
			err = pairing.ErrKey
		default:
			err = d.dispatch(ctx, operation{req: req, reply: &reply, busy: busy})
		}
	}

	reply.Failed = err != nil

	payload, _ := json.Marshal(reply)
	if err == nil && req.Action == actionConsent && reply.Ready {
		return string(payload), req.Exchange.Local
	}

	return string(payload), ""
}
