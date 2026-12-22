package session

import "github.com/milkeclair/sandwich/app/internal/security/pairing"

// Recovery は直前の接続相手だけに再試行を認めます。
type Recovery struct {
	peer    pairing.Device
	local   string
	attempt int
}

// RetryPlan は画面に返す今回の試行番号、上限、待ち時間です。
type RetryPlan struct {
	Attempt int `json:"attempt"`
	Limit   int `json:"limit"`
	Seconds int `json:"seconds"`
}

// Reset は新しい接続の開始時と、共有の成立時に呼び出します。
func (r *Recovery) Reset(peer pairing.Device, local string) {
	*r = Recovery{peer: peer, local: local}
}

// Next は通信断が続く間だけ再試行を予約し、手動切断や拒否で打ち切ります。
func (r *Recovery) Next(peer pairing.Device, local, reason string) *RetryPlan {
	delays := [...]int{1, 2, 4}
	if local == "" || local != r.local || !peer.Bound() || peer != r.peer || r.attempt >= len(delays) {
		return nil
	}
	switch reason {
	case "lost", "disconnected", "failed", "busy", "unavailable":
		seconds := delays[r.attempt]
		r.attempt++
		return &RetryPlan{Attempt: r.attempt, Limit: len(delays), Seconds: seconds}
	default:
		*r = Recovery{}
		return nil
	}
}
