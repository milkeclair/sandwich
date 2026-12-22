package main

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const target = "https://test.example/"

func TestSubframe(t *testing.T) {
	if allowed(webMessage{origin: &application.OriginInfo{Origin: "about:blank"}, text: "sandwich:abc:minimise"}, sender{platform: "darwin", token: "abc"}) {
		t.Fatal("子フレームを許可")
	}
}

func TestMainFrame(t *testing.T) {
	if !allowed(webMessage{origin: &application.OriginInfo{Origin: "about:blank", IsMainFrame: true}, text: "sandwich:abc:minimise"}, sender{platform: "darwin", token: "abc"}) {
		t.Fatal("メインフレームを拒否")
	}
}

func TestForeignTop(t *testing.T) {
	if allowed(webMessage{origin: &application.OriginInfo{Origin: "about:blank", TopOrigin: "https://other.example/"}, text: "sandwich:abc:minimise"}, sender{platform: "windows", token: "abc"}) {
		t.Fatal("外部ページを許可")
	}
}

func TestLinuxChild(t *testing.T) {
	if allowed(webMessage{origin: &application.OriginInfo{Origin: "about:blank"}, text: "sandwich:minimise"}, sender{platform: "linux", token: "nonce"}) {
		t.Fatal("トップのURLだけで許可")
	}
}

func TestLinuxMain(t *testing.T) {
	if !allowed(webMessage{origin: &application.OriginInfo{Origin: "about:blank"}, text: "sandwich:nonce:minimise"}, sender{platform: "linux", token: "nonce"}) {
		t.Fatal("アプリの要求を拒否")
	}
}

func TestLinuxForeign(t *testing.T) {
	if allowed(webMessage{origin: &application.OriginInfo{Origin: "https://other.example/"}, text: "sandwich:nonce:minimise"}, sender{platform: "linux", token: "nonce"}) {
		t.Fatal("外部ページを許可")
	}
}
