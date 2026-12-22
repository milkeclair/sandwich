// Package receiver は画面の有無にかかわらず端末の受付と共有を管理する。
package receiver

import (
	"path/filepath"
	"runtime"

	"github.com/milkeclair/sandwich/app/internal/application/role/host"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
)

// Host の設定変更、起動と終了は呼び出し側で直列化する。
type Host struct {
	Devices *wailsapi.Devices
	Signals *signaling.Client
	Session *host.Session
	marker  string
	paused  bool
}

// Configure は接続先を変えても保存に失敗した停止指示を維持する。
func (h *Host) Configure(file, origin string, status, sharing func(string)) {
	h.Close()
	h.marker = filepath.Join(filepath.Dir(file), "receiving-stopped")
	devices := wailsapi.NewHostDevices(origin, h.marker)
	signals := signaling.WithVault(origin, devices)
	// 変更前の通信から遅れて届いた通知を、新しい共有に反映させない。
	current := &host.Session{
		Restore:   devices.Restore,
		Register:  devices.RegisterViewer,
		Displayed: devices.Displayed,
		Offer: func(local, sdp string) bool {
			signature, err := devices.SignOffer(local, sdp)

			return err == nil && signals.SendOffer(local, signaling.Offer{SDP: sdp, Signature: signature})
		},
	}
	if runtime.GOOS != "android" {
		current.Sharing = sharing
		signals.StartupStatus = status
		signals.CanApprove = input.CanApprove
		signals.CanShare = input.CanApprove
		signals.Start = func(local string, reply func(string)) {
			current.Begin(local, devices.StartHost, reply)
		}
	}

	signals.CancelPending = current.CancelPending
	signals.Answer = current.Answer
	signals.Inspect = devices.Inspect
	signals.Reveal = devices.Reveal
	signals.AnswerRDP = devices.AnswerRDP
	signals.AnswerVNC = devices.AnswerVNC
	signals.SignHost = devices.SignHost
	signals.Receiver = devices.Receiver
	signals.SetPaused(h.Stopped())
	signals.Registration = current.Renew
	signals.ViewerRevoked = current.ViewerRevoked
	h.Devices, h.Signals, h.Session = devices, signals, current
}

// Busy は端末登録を変更できない間に true を返す。
func (h *Host) Busy() bool {
	return h.Session != nil && (h.Session.Busy() || h.Signals.Busy())
}

// Close は次回起動時の受信設定を変えずに共有と受付を終了する。
func (h *Host) Close() {
	if h.Session == nil {
		return
	}

	h.Session.Stop()
	h.Signals.Close()
	h.Devices.Close()
	h.Session, h.Signals, h.Devices = nil, nil, nil
}
