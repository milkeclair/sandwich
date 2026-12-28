//go:build freerdp && cgo

package main

import "testing"

func TestHandoffRetainsScreen(t *testing.T) {
	desktop := &runtimeState{handoffViewer: &viewerHandoff{local: "verified"}}
	var ended bool

	if !desktop.holdHandoffEnd("verified", func(bool) { ended = true }) || ended {
		t.Fatal("通常共有の準備中に RDP の画面を閉じました")
	}

	desktop.handoffViewer.end(true)

	if !ended {
		t.Fatal("準備が終わっても RDP の終了が反映されません")
	}
}

func TestHandoffOtherScreen(t *testing.T) {
	desktop := &runtimeState{handoffViewer: &viewerHandoff{local: "verified"}}

	if desktop.holdHandoffEnd("other", func(bool) {}) {
		t.Fatal("別のセッションの終了を保留しました")
	}
}

func TestVNCSource(t *testing.T) {
	handoff := &viewerHandoff{viewer: &runtimeState{}, transition: handoffState{prepared: true}}

	if handoff.afterVNC() != nil {
		t.Fatal("WayVNC の操作中に通常共有を開始しました")
	}

	handoff.end = func(bool) {}

	if handoff.afterVNC() == nil {
		t.Fatal("WayVNC 終了後に準備済みの通常共有を開始できません")
	}
}

func TestVNCPreparation(t *testing.T) {
	handoff := &viewerHandoff{viewer: &runtimeState{}, end: func(bool) {}}

	if handoff.afterVNC() != nil {
		t.Fatal("準備が終わる前に通常共有を開始しました")
	}

	handoff.transition.prepared = true

	if handoff.afterVNC() == nil {
		t.Fatal("WayVNC 終了後に準備が終わっても通常共有を開始できません")
	}
}
