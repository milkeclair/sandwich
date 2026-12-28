// Package receiver は画面の有無にかかわらず端末の受付と共有を管理する。
package receiver

import (
	"context"
	"path/filepath"
	"runtime"

	"github.com/milkeclair/sandwich/app/internal/application/role/host"
	"github.com/milkeclair/sandwich/app/internal/device/clipboard"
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
	admin   *administrativeSlot
}

type notifications struct {
	Status, Sharing func(string)
}

type Config struct {
	notifications
	Clipboard    clipboard.Port
	File, Origin string
	Handoff      func(context.Context) error
}

// Configure は接続先を変えても保存に失敗した停止指示を維持する。
func (h *Host) Configure(config Config) {
	h.Close()
	h.marker = filepath.Join(filepath.Dir(config.File), "receiving-stopped")
	devices, signals := config.connect(h.marker)
	admin := &administrativeSlot{}
	current := config.newSession(devices, signals)
	config.bindSharing(handoffBinding{signals, devices, current})

	signals.CancelPending = current.CancelPending
	signals.Answer = current.Answer
	bindDevices(signals, devices)
	config.bindHandoff(handoffBinding{signals, devices, current})

	if runtime.GOOS == "windows" && runtime.GOARCH == "amd64" {
		current.Administrative = admin.attach(devices)
	}

	signals.SetPaused(h.Stopped())
	signals.Registration = current.Renew
	signals.ViewerRevoked = current.ViewerRevoked
	h.Devices, h.Signals, h.Session, h.admin = devices, signals, current, admin
}

// newSession は変更前の通信の通知を新しい共有に反映させない。
func (config Config) newSession(devices *wailsapi.Devices, signals *signaling.Client) *host.Session {
	return &host.Session{
		Clipboard: config.Clipboard,
		Restore:   devices.Restore,
		Register:  devices.RegisterViewer,
		Displayed: devices.Displayed,
		Offer: func(local, sdp string) bool {
			signature, err := devices.SignOffer(local, sdp)

			return err == nil && signals.SendOffer(local, signaling.Offer{SDP: sdp, Signature: signature})
		},
	}
}

func (config Config) bindSharing(binding handoffBinding) {
	signals, devices, current := binding.signals, binding.devices, binding.session
	if runtime.GOOS != "android" {
		current.Sharing = config.Sharing
		signals.StartupStatus = config.Status
		signals.CanApprove = input.CanApprove
		signals.CanShare = input.CanApprove
		signals.Start = func(local string, reply func(string)) {
			current.Begin(local, host.Callbacks{Start: devices.StartHost, Reply: reply})
		}
	}
}

func bindDevices(signals *signaling.Client, devices *wailsapi.Devices) {
	signals.Inspect = devices.Inspect
	signals.Reveal = devices.Reveal
	signals.AnswerRDP = devices.RecoveryAnswer(authentication.RDP)
	signals.AnswerVNC = devices.RecoveryAnswer(authentication.VNC)
	signals.AnswerConsoleLogin = devices.RecoveryAnswer(authentication.PhysicalSignIn)
	signals.SignHost = devices.SignHost
	signals.Nickname = devices.Nickname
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

	if h.admin != nil {
		h.admin.close()
		h.admin = nil
	}

	h.Session.Stop()
	h.Signals.Close()
	h.Devices.Close()
	h.Session, h.Signals, h.Devices = nil, nil, nil
}
