package session

import (
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

// LoginTimeout はOSログイン時に通常受付の準備を待つ時間。
const LoginTimeout = time.Minute

// Recovery は直前の接続相手だけに再試行を認めます。
type Recovery struct {
	peer    pairing.Device
	local   string
	attempt int
	handoff time.Time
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
	*r = Recovery{peer: peer, local: local, handoff: time.Now()}
}

// DesktopTarget はログイン画面からの引き継ぎ中だけ、その画面で照合した登録先を返す。
func (r Recovery) DesktopTarget() (pairing.Device, bool) {
	if r.handoff.IsZero() {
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

	desktopOnly := !r.handoff.IsZero()
	seconds := delays[r.attempt]

	switch reason {
	case "unavailable":
		if desktopOnly {
			seconds = r.waitLogin(seconds)
		}
	case "lost", "disconnected", "failed", "busy":
	case "screen_unavailable":
		// 通常受付が始まっていて画面だけが未準備なら、ログインの期限まで待たない。
		if !desktopOnly {
			*r = Recovery{}

			return nil
		}
	default:
		*r = Recovery{}

		return nil
	}

	r.attempt++

	return &RetryPlan{Attempt: r.attempt, Limit: len(delays), Seconds: seconds, DesktopOnly: desktopOnly}
}

// 仲介先が即座に未受付を返すと、通常の再試行は合計7秒で終わる。
// 2回目はその時点、最後はログインの準備期限まで残し、通信に費やした時間を差し引く。
func (r Recovery) waitLogin(minimum int) int {
	const normalWindow = 7 * time.Second
	targets := [...]time.Duration{time.Second, normalWindow, LoginTimeout}
	remaining := time.Until(r.handoff.Add(targets[r.attempt]))

	return max(minimum, int((remaining+time.Second-1)/time.Second))
}
