//go:build !android

package receiver

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

const origin = "https://sandwich.example/"

func TestChangeEndpoint(t *testing.T) {
	file := filepath.Join(t.TempDir(), "endpoint")
	var host Host
	host.Configure(Config{File: file, Origin: origin, Status: nil, Sharing: nil})
	defer host.Close()
	start := host.Signals.Start
	host.Configure(Config{File: file, Origin: "https://next.example/", Status: nil, Sharing: nil})
	start("12345678-1234-4234-9234-123456789012", func(string) {
		t.Fatal("変更前の仲介先が終了後も共有処理を呼び出した")
	})
}

func TestStopAcrossEndpoints(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "blocked")
	if err := os.WriteFile(dir, nil, privateFile); err != nil {
		t.Fatal(err)
	}

	var host Host
	file := filepath.Join(dir, "endpoint")
	host.Configure(Config{File: file, Origin: origin, Status: nil, Sharing: nil})
	defer host.Close()

	if err := host.SetPaused(true); err == nil {
		t.Fatal("保存先に書き込めない状況を再現できない")
	}

	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}

	host.Configure(Config{File: file, Origin: "https://next.example/", Status: nil, Sharing: nil})

	if !host.Stopped() {
		t.Fatal("接続先の変更で保存に失敗した停止指示が失われた")
	}
}

func TestCloseDuringStartup(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")
	file := filepath.Join(t.TempDir(), "endpoint")
	synctest.Test(t, func(t *testing.T) {
		var host Host
		host.Configure(Config{File: file, Origin: origin, Status: nil, Sharing: nil})
		var stopped bool
		host.Signals.Receiver = func(ctx context.Context) (*signaling.Receiver, error) {
			<-ctx.Done()
			stopped = true

			return nil, ctx.Err()
		}
		host.Listen()
		synctest.Wait()
		host.Close()
		synctest.Wait()

		if !stopped {
			t.Fatal("終了時に起動中の受信処理が取り消されなかった")
		}
	})
}

func TestNotifications(t *testing.T) {
	var startup, sharing string
	var host Host
	host.Configure(Config{
		File: filepath.Join(t.TempDir(), "endpoint"), Origin: origin,
		Status:  func(value string) { startup = value },
		Sharing: func(value string) { sharing = value },
	})
	defer host.Close()

	host.Signals.StartupStatus("ready")
	host.Session.Sharing("active")

	if startup != "ready" || sharing != "active" {
		t.Fatal("受付と共有の通知がそれぞれの通知先に届きません")
	}
}
