package main

import "testing"

func TestStartingLabel(t *testing.T) {
	if label := stopLabel("starting"); label != "受信を停止" {
		t.Fatal(label)
	}
}

func TestResumingLabel(t *testing.T) {
	if label := stopLabel("resuming"); label != "再接続を取り消す" {
		t.Fatal(label)
	}
}

func TestSharingLabel(t *testing.T) {
	if label := stopLabel("sharing"); label != "切断" {
		t.Fatal(label)
	}
}
