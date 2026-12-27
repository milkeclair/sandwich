package main

import "testing"

func TestHandoffRetainsScreen(t *testing.T) {
	desktop := &runtimeState{handoffViewer: &viewerHandoff{local: "verified"}}
	var ended bool

	if !desktop.holdHandoffEnd("verified", func() { ended = true }) || ended {
		t.Fatal("通常共有の準備中に RDP の画面を閉じました")
	}

	desktop.handoffViewer.end()

	if !ended {
		t.Fatal("準備が終わっても RDP の終了が反映されません")
	}
}

func TestHandoffOtherScreen(t *testing.T) {
	desktop := &runtimeState{handoffViewer: &viewerHandoff{local: "verified"}}

	if desktop.holdHandoffEnd("other", func() {}) {
		t.Fatal("別のセッションの終了を保留しました")
	}
}
