package main

import (
	"context"
	"encoding/json"
	"runtime"

	"github.com/milkeclair/sandwich/app/internal/application/consoleagent"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type administrativeSetup struct {
	devices *wailsapi.Devices
	cancel  context.CancelFunc
	window  application.Window
	request administrativeRequest
}

type administrativeRequest struct {
	Action string
	Seq    int
	Device pairing.Device
}

func (desktop *runtimeState) prepareAdministrative(win application.Window, raw string) {
	if desktop.window == nil || desktop.window != win {
		return
	}

	var request administrativeRequest
	if len(raw) > 512 || json.Unmarshal([]byte(raw), &request) != nil || request.Seq <= 0 {
		return
	}

	if request.Action == "administrative-allow" || request.Action == "administrative-revoke" {
		desktop.saveAdministrative(win, request)

		return
	}

	if request.Action != "administrative-prepare" || runtime.GOOS != osWindows ||
		desktop.administrativeSetup != nil || !desktop.administrativeIdle() || !input.CanGrant() {
		replyAdministrative(win, administrativeResponse{seq: request.Seq})

		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	setup := &administrativeSetup{devices: desktop.host.Devices, cancel: cancel, window: win, request: request}
	desktop.administrativeSetup = setup

	go desktop.runAdministrativeSetup(ctx, setup)
}

func (desktop *runtimeState) runAdministrativeSetup(ctx context.Context, setup *administrativeSetup) {
	win, request := setup.window, setup.request
	var channel input.AdministrativeChannel

	if setup.devices.KnownAdministrativePeer(ctx, request.Device) {
		channel, _ = consoleagent.Prepare(ctx, func() bool { return ctx.Err() == nil })
	}

	desktop.lock.Lock()
	defer desktop.lock.Unlock()
	defer desktop.finishAdministrativeSetup(setup)

	prepared := desktop.administrativeSetup == setup && desktop.window == win &&
		desktop.administrativeIdle() && desktop.host.PrepareAdministrative(ctx, request.Device, channel)
	if !prepared {
		setup.cancel()

		if channel != nil {
			_ = channel.Close()
		}
	}

	if desktop.window == win {
		replyAdministrative(win, administrativeResponse{seq: request.Seq, prepared: prepared})
	}
}

func (desktop *runtimeState) finishAdministrativeSetup(setup *administrativeSetup) {
	if desktop.administrativeSetup == setup {
		desktop.administrativeSetup = nil
	}
}

func (desktop *runtimeState) cancelAdministrativeSetup() {
	if setup := desktop.administrativeSetup; setup != nil {
		setup.cancel()
		desktop.finishAdministrativeSetup(setup)
	}
}

func (desktop *runtimeState) administrativeIdle() bool {
	return desktop.host.Devices != nil && desktop.host.Stopped() && !desktop.host.Busy()
}

type administrativeResponse struct {
	seq      int
	prepared bool
}

func replyAdministrative(win application.Window, result administrativeResponse) {
	notice := "準備できませんでした。受信停止と補助プログラムの導入状況を確認してください。"
	if result.prepared {
		notice = "管理操作を準備しました。受信を開始し、25秒以内にこの端末から接続してください。"
	}

	administrativeNotice{seq: result.seq, text: notice}.send(win)
}

type administrativeNotice struct {
	seq  int
	text string
}

func (notice administrativeNotice) send(win application.Window) {
	payload, _ := json.Marshal(struct {
		Seq    int    `json:"seq"`
		Notice string `json:"notice"`
	}{Seq: notice.seq, Notice: notice.text})
	win.ExecJS("window.deviceReply?.(" + string(payload) + ")")
}

func (desktop *runtimeState) saveAdministrative(win application.Window, request administrativeRequest) {
	notice := "管理操作の許可を更新できません。"
	allowed := request.Action == "administrative-allow"

	if runtime.GOOS == osWindows && desktop.host.Devices != nil &&
		(!allowed || desktop.administrativeIdle() && input.CanGrant()) &&
		desktop.host.Devices.SetupAdministrative(context.Background(), pairing.AdministrativeGrant{Device: request.Device, Allowed: allowed}) {
		notice = "この端末の管理操作の許可を取り消しました。"
		if allowed {
			notice = "この端末に管理操作を許可しました。"
		}
	}

	administrativeNotice{seq: request.Seq, text: notice}.send(win)
}
