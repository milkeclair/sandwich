package main

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"testing"
)

const target = "https://test.example/"

func TestSubframe(t *testing.T) {
	if trusted(&application.OriginInfo{Origin: target}, target, "darwin") {
		t.Fatal("子フレームを許可")
	}
}
func TestMainFrame(t *testing.T) {
	if !trusted(&application.OriginInfo{Origin: target, IsMainFrame: true}, target, "darwin") {
		t.Fatal("メインフレームを拒否")
	}
}
func TestForeignTop(t *testing.T) {
	if trusted(&application.OriginInfo{Origin: target, TopOrigin: "https://other.example/"}, target, "windows") {
		t.Fatal("外部ページを許可")
	}
}

func TestLinuxChild(t *testing.T) {
	if allowed(&application.OriginInfo{Origin: target}, target, "linux", "nonce", "sandwich:minimise") {
		t.Fatal("トップのURLだけで許可")
	}
}
func TestLinuxMain(t *testing.T) {
	if !allowed(&application.OriginInfo{Origin: target}, target, "linux", "nonce", "sandwich:nonce:minimise") {
		t.Fatal("アプリの要求を拒否")
	}
}
func TestLinuxForeign(t *testing.T) {
	if allowed(&application.OriginInfo{Origin: "https://other.example/"}, target, "linux", "nonce", "sandwich:nonce:minimise") {
		t.Fatal("外部ページを許可")
	}
}
