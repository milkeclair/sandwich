// Package receiver は画面の有無にかかわらず端末の受付と共有を管理する。
package receiver

import (
	"path/filepath"
	"runtime"

	"github.com/milkeclair/sandwich/app/internal/application/role/host"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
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

type Config struct {
	File, Origin    string
	Status, Sharing func(string)
	RDPSession      bool
}

// Configure は接続先を変えても保存に失敗した停止指示を維持する。
func (h *Host) Configure(config Config) {
	h.Close()
	h.marker = filepath.Join(filepath.Dir(config.File), "receiving-stopped")
	devices := config.devices(h.marker)
	signals := signaling.WithVault(config.Origin, devices)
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
	config.bind(signals, binding{devices, current})
	signals.SetPaused(h.Stopped())
	h.Devices, h.Signals, h.Session = devices, signals, current
}

func (config Config) devices(marker string) *wailsapi.Devices {
	if config.RDPSession && runtime.GOOS == "windows" {
		return wailsapi.NewRDPHostDevices(config.Origin, marker)
	}

	return wailsapi.NewHostDevices(config.Origin, marker)
}

type binding struct {
	devices *wailsapi.Devices
	session *host.Session
}

func (config Config) bind(signals *signaling.Client, bound binding) {
	devices, current := bound.devices, bound.session
	bindDevices(signals, devices)
	signals.CancelPending = current.CancelPending
	signals.Registration = current.Renew
	signals.ViewerRevoked = current.ViewerRevoked
	signals.Answer = current.Answer
	if runtime.GOOS == "android" {
		return
	}

	current.Sharing = config.Sharing
	signals.StartupStatus = config.Status
	if config.RDPSession && runtime.GOOS == "windows" {
		bindRDPSession(signals, devices)

		return
	}

	signals.CanApprove = input.CanApprove
	signals.CanShare = input.CanApprove
	signals.Start = func(local string, reply func(string)) {
		current.Begin(local, host.Callbacks{Start: devices.StartHost, Reply: reply})
	}
}

func bindDevices(signals *signaling.Client, devices *wailsapi.Devices) {
	signals.Inspect = devices.Inspect
	signals.Reveal = devices.Reveal
	signals.AnswerRDP = devices.RecoveryAnswer(authentication.RDP)
	signals.AnswerVNC = devices.RecoveryAnswer(authentication.VNC)
	signals.SignHost = devices.SignHost
	signals.Receiver = devices.Receiver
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
