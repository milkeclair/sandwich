package main

import "testing"

func TestVNCSource(t *testing.T) {
	handoff := &viewerHandoff{viewer: &runtimeState{}, transition: handoffState{prepared: true}}

	if handoff.afterRecovery() != nil {
		t.Fatal("WayVNC の操作中に通常共有を開始しました")
	}

	handoff.end = func(bool) {}

	if handoff.afterRecovery() == nil {
		t.Fatal("WayVNC 終了後に準備済みの通常共有を開始できません")
	}
}

func TestVNCPreparation(t *testing.T) {
	handoff := &viewerHandoff{viewer: &runtimeState{}, end: func(bool) {}}

	if handoff.afterRecovery() != nil {
		t.Fatal("準備が終わる前に通常共有を開始しました")
	}

	handoff.transition.prepared = true

	if handoff.afterRecovery() == nil {
		t.Fatal("WayVNC 終了後に準備が終わっても通常共有を開始できません")
	}
}
