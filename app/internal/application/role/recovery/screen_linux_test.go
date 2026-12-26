//go:build linux && !android

package recovery

import (
	"errors"
	"io"
	"net"
	"testing"
	"testing/synctest"
	"time"
)

func TestRetireScreen(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var screen Screen
		local, server := net.Pipe()
		defer func() { _ = server.Close() }()

		if !screen.attach(local) {
			t.Fatal("画面を登録できません")
		}

		done := make(chan struct{})
		go func() { defer close(done); screen.Retire() }()
		synctest.Wait()

		var reply [1]byte
		if _, err := server.Read(reply[:]); !errors.Is(err, io.EOF) {
			t.Fatal("古い画面に入力できます", err)
		}

		select {
		case <-done:
			t.Fatal("通知完了前に受付が終了しました")
		default:
		}

		start := time.Now()
		screen.finish()
		<-done

		if !time.Now().Equal(start) {
			t.Fatal("通知完了後も受付を占有しています")
		}
	})
}

func TestRetireDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var screen Screen
		local, server := net.Pipe()
		defer func() { _ = server.Close() }()

		if !screen.attach(local) {
			t.Fatal("画面を登録できません")
		}

		start := time.Now()
		screen.Retire()

		if time.Since(start) != drainTimeout {
			t.Fatal("応答のない相手を待つ期限が異なります")
		}
	})
}

func TestRetireBeforeDial(t *testing.T) {
	var screen Screen
	screen.Retire()
	local, server := net.Pipe()
	defer func() { _ = local.Close() }()
	defer func() { _ = server.Close() }()

	if screen.attach(local) {
		t.Fatal("画面交代の後で接続を開始しました")
	}
}

func TestReconnectScreen(t *testing.T) {
	var screen Screen
	local, server := net.Pipe()
	defer func() { _ = local.Close() }()
	defer func() { _ = server.Close() }()

	if !screen.attach(local) {
		t.Fatal("画面を登録できません")
	}

	screen.finish()

	if !screen.attach(local) {
		t.Fatal("通常切断後の再接続が拒否されました")
	}

	screen.finish()
}
