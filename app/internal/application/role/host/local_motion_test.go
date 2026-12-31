package host

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestLocalMoves(t *testing.T) {
	var report moveReport
	var sample map[string]int64
	report.local.enabled = func() bool { return true }
	report.local.notify = func(_ string, value string) {
		if err := json.Unmarshal([]byte(value), &sample); err != nil {
			t.Fatal(err)
		}
	}
	start := time.Now()
	report.poll(start)
	report.count("moveReceived")
	report.poll(start.Add(time.Second))

	if sample["moveReceived"] != 1 {
		t.Fatal(sample)
	}
}

func TestLocalPrivacy(t *testing.T) {
	var report moveReport
	report.local.enabled = func() bool { return true }
	report.local.notify = func(string, string) {}
	report.poll(time.Now())
	report.count("moveReceived")
	report.measure(true)
	report.count("moveReceived")
	result := map[string]int64{}
	report.write(result)

	if result["moveReceived"] != 1 {
		t.Fatal(result)
	}
}

func TestLocalContinuity(t *testing.T) {
	var report moveReport
	report.local.enabled = func() bool { return true }
	report.local.notify = func(string, string) {}
	report.poll(time.Now())
	report.count("moveReceived")
	report.measure(true)
	report.measure(false)

	if report.totals["moveReceived"] != 1 {
		t.Fatal(report.totals)
	}
}

func TestLocalStopped(t *testing.T) {
	var report moveReport
	enabled := true
	report.local.enabled = func() bool { return enabled }
	report.local.notify = func(string, string) { t.Fatal("記録停止後に通知") }
	start := time.Now()
	report.poll(start)
	enabled = false
	report.poll(start.Add(time.Second))

	if report.totals != nil {
		t.Fatal("記録停止後も計測中")
	}
}

func TestWrongSession(t *testing.T) {
	var session Session
	_, cancel := context.WithCancel(t.Context())
	defer cancel()
	session.id = "12345678-1234-4234-9234-123456789012"
	session.cancel = cancel
	session.Receive(`{"kind":"recordMoves","id":"12345678-1234-4234-9234-123456789013","enabled":true}`, Callbacks{})

	if session.localMoves.Load() {
		t.Fatal("別の共有から開始")
	}
}

func TestLocalStart(t *testing.T) {
	var session Session
	_, cancel := context.WithCancel(t.Context())
	defer cancel()
	session.id = "12345678-1234-4234-9234-123456789012"
	session.cancel = cancel
	session.Receive(`{"kind":"recordMoves","id":"12345678-1234-4234-9234-123456789012","enabled":true}`, Callbacks{})

	if !session.localMoves.Load() {
		t.Fatal("現在の接続で計測が有効にならない")
	}
}

func TestRemotePrivacy(t *testing.T) {
	var report moveReport
	var sample map[string]int64
	report.measure(true)
	report.count("moveReceived")
	report.local.enabled = func() bool { return true }
	report.local.notify = func(_ string, value string) {
		if err := json.Unmarshal([]byte(value), &sample); err != nil {
			t.Fatal(err)
		}
	}
	report.poll(time.Now())
	report.stop()

	if sample["moveReceived"] != 0 {
		t.Fatal(sample)
	}
}
