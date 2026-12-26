package session

import "github.com/milkeclair/sandwich/app/internal/security/pairing"

// Recovery は直前の接続相手だけに再試行を認めます。
type Recovery struct {
	peer        pairing.Device
	local       string
	attempt     int
	desktopOnly bool
}

// RetryPlan は画面に返す今回の試行番号、上限、待ち時間です。
type RetryPlan struct {
	Attempt     int  `json:"attempt"`
	Limit       int  `json:"limit"`
	Seconds     int  `json:"seconds"`
	DesktopOnly bool `json:"desktopOnly,omitempty"`
}

// Reset は新しい接続の開始時と、共有の成立時に呼び出します。
func (r *Recovery) Reset(peer pairing.Device, local string) {
	*r = Recovery{peer: peer, local: local}
}

// Handoff は復旧用の認証を繰り返さず、通常共有の受付だけを待つ。
func (r *Recovery) Handoff(peer pairing.Device, local string) {
	*r = Recovery{peer: peer, local: local, desktopOnly: true}
}

// DesktopTarget はログイン画面からの引き継ぎ中だけ、その画面で照合した登録先を返す。
func (r Recovery) DesktopTarget() (pairing.Device, bool) {
	if !r.desktopOnly {
		return pairing.Device{}, false
	}

	return r.peer, true
}

type Failure struct {
	Peer          pairing.Device
	Local, Reason string
}

// Next は通信断が続く間だけ再試行を予約し、手動切断や拒否で打ち切ります。
func (r *Recovery) Next(failure Failure) *RetryPlan {
	peer, local, reason := failure.Peer, failure.Local, failure.Reason

	delays := [...]int{1, 2, 4}
	if local == "" || local != r.local || !peer.Bound() || peer != r.peer || r.attempt >= len(delays) {
		return nil
	}

	// ログイン直後は通常の受付が画面共有より先に起動することがある。
	if r.desktopOnly && reason == "screen_unavailable" {
		reason = "unavailable"
	}

	switch reason {
	case "lost", "disconnected", "failed", "busy", "unavailable":
		seconds := delays[r.attempt]
		r.attempt++

		return &RetryPlan{Attempt: r.attempt, Limit: len(delays), Seconds: seconds, DesktopOnly: r.desktopOnly}
	default:
		*r = Recovery{}

		return nil
	}
}
