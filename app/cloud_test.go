//go:build !android

package main

import (
	"strings"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

func TestCloudSetup(t *testing.T) {
	form := cloudMarkup(setupPage, "local")
	if !strings.Contains(form, "sandwich:local:cloud:") || !strings.Contains(form, signaling.ManagementCallback) || strings.Contains(form, "CLOUD_NONCE") {
		t.Fatal("初回設定の送信元と管理用の戻り先を確認してください")
	}
}

func TestCloudWorker(t *testing.T) {
	worker, err := workerModule()
	if err != nil || !strings.Contains(worker.Script, "cloudflare:workers") || !strings.Contains(worker.Script, "Colin McDonnell") || !strings.Contains(worker.Script, "Room") {
		t.Fatal("Workerと同梱ライセンスを読み込めません", err)
	}
}

func TestCloudDisabled(t *testing.T) {
	if cloudMarkup(screen, "") != screen {
		t.Fatal("デスクトップ以外に管理用画面を追加しました")
	}
}

func TestResumeAfterUpdate(t *testing.T) {
	desktop := runtimeState{}
	calls := 0
	desktop.resumeCloud = func() { calls++ }
	desktop.cancelCloud = func() {}
	desktop.finishWorker()

	if calls != 0 {
		t.Fatal("配備中に受付を再開しました")
	}

	desktop.cancelCloud = nil
	desktop.finishWorker()
	desktop.finishWorker()

	if calls != 1 {
		t.Fatal("受付の再開回数", calls)
	}
}
