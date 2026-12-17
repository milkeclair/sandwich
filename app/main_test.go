package main

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const target = "https://test.example/"

func TestSubframe(t *testing.T) {
	if allowed(&application.OriginInfo{Origin: "about:blank"}, "darwin", "abc", "sandwich:abc:minimise") {
		t.Fatal("子フレームを許可")
	}
}

func TestMainFrame(t *testing.T) {
	if !allowed(&application.OriginInfo{Origin: "about:blank", IsMainFrame: true}, "darwin", "abc", "sandwich:abc:minimise") {
		t.Fatal("メインフレームを拒否")
	}
}

func TestForeignTop(t *testing.T) {
	if allowed(&application.OriginInfo{Origin: "about:blank", TopOrigin: "https://other.example/"}, "windows", "abc", "sandwich:abc:minimise") {
		t.Fatal("外部ページを許可")
	}
}

func TestLinuxChild(t *testing.T) {
	if allowed(&application.OriginInfo{Origin: "about:blank"}, "linux", "nonce", "sandwich:minimise") {
		t.Fatal("トップのURLだけで許可")
	}
}

func TestLinuxMain(t *testing.T) {
	if !allowed(&application.OriginInfo{Origin: "about:blank"}, "linux", "nonce", "sandwich:nonce:minimise") {
		t.Fatal("アプリの要求を拒否")
	}
}

func TestLinuxForeign(t *testing.T) {
	if allowed(&application.OriginInfo{Origin: "https://other.example/"}, "linux", "nonce", "sandwich:nonce:minimise") {
		t.Fatal("外部ページを許可")
	}
}
