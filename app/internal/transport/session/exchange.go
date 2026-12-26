// Package session は接続交渉の順序と受信待機の再開条件を管理します。
package session

import (
	"encoding/json"
	"sync"
	"time"
)

const (
	answerType = "answer"
)

type phase uint8

const (
	initial phase = iota
	challenged
	proved
	waiting
	introduced
	disclosed
	comparing
	pending
	permissions
	offered
	answered
	rejected
)

// Exchange は一つの接続要求だけに使用します。送受信を直列化します。
type Exchange struct {
	mu      sync.Mutex
	host    bool
	phase   phase
	retries int
}

// New は接続を開始する側と受ける側を区別します。
func New(host bool) *Exchange { return &Exchange{host: host} }

// Receive はこの段階で受け取れるメッセージだけを通します。
func (x *Exchange) Receive(payload []byte) bool {
	x.mu.Lock()
	defer x.mu.Unlock()

	message := kind(payload)
	switch message {
	case "lease":
		return x.phase == answered
	case "challenge":
		return x.advance(initial, challenged)
	}

	if x.host {
		return x.receiveHost(message)
	}

	return x.receiveViewer(message)
}

func (x *Exchange) receiveHost(message string) bool {
	switch message {
	case "ready":
		return x.ready()
	case "request":
		return x.advance(waiting, introduced)
	case "viewerKey":
		return x.advance(disclosed, comparing)
	case "checked":
		return x.advance(comparing, pending)
	case answerType:
		return x.advance(offered, answered)
	}

	return false
}

func (x *Exchange) receiveViewer(message string) bool {
	switch message {
	case "owner":
		return x.advance(proved, introduced)
	case "hostKey":
		return x.advance(introduced, disclosed)
	case "offer":
		return x.advance(pending, offered)
	}

	return false
}

// Send は応答の二重送信と役割が異なる操作を拒否します。
func (x *Exchange) Send(payload string) bool {
	x.mu.Lock()
	defer x.mu.Unlock()

	switch kind([]byte(payload)) {
	case "proof":
		return x.advance(challenged, proved)
	case "hostKey":
		return x.host && x.advance(introduced, disclosed)
	case "viewerKey":
		return !x.host && x.advance(disclosed, comparing)
	case "checked":
		return !x.host && x.advance(comparing, pending)
	case "reject":
		return x.host && (x.advance(comparing, rejected) || x.advance(pending, rejected) || x.advance(permissions, rejected))
	case "permissions":
		return x.host && x.advance(pending, permissions)
	case "offer":
		return x.host && (x.advance(pending, offered) || x.advance(permissions, offered))
	case answerType:
		return !x.host && x.advance(offered, answered)
	}

	return false
}

// IsLease は登録確認の通知を接続交渉と同じ形式で判定します。
func IsLease(payload []byte) bool {
	return kind(payload) == "lease"
}

func kind(payload []byte) string {
	var msg struct{ Type string }
	if json.Unmarshal(payload, &msg) != nil {
		return ""
	}

	return msg.Type
}

func (x *Exchange) advance(from, to phase) bool {
	if x.phase != from {
		return false
	}

	x.phase = to

	return true
}

// Retry は相手が決まる前の受信側の通信断だけを再試行します。
func (x *Exchange) Retry() time.Duration {
	x.mu.Lock()
	defer x.mu.Unlock()
	// 承認要求が届いた後に以前の待機状態を復元すると、別の相手の要求と混同する。
	if !x.host || x.phase > waiting {
		return 0
	}

	seconds := [...]int{1, 2, 4, 8, 16, 30, 60}

	delay := time.Duration(seconds[x.retries]) * time.Second
	if x.retries < len(seconds)-1 {
		x.retries++
	}

	x.phase = initial

	return delay
}

// HostCommand は操作画面から送信できる受信側の応答を限定する。
func HostCommand(payload string) bool {
	return kind([]byte(payload)) == "reject"
}

// IsAnswer は操作側の登録確認期限を開始する応答を識別します。
func IsAnswer(payload string) bool { return kind([]byte(payload)) == answerType }

// LeaseDuration は両端で登録の確認を待てる時間です。
const LeaseDuration = 2 * time.Minute

func (x *Exchange) ready() bool {
	if !x.advance(proved, waiting) {
		return false
	}

	x.retries = 0

	return true
}
