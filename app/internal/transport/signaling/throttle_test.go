package signaling

import (
	"context"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"github.com/milkeclair/sandwich/app/internal/transport/session"
)

func TestLimitedResume(t *testing.T) {
	result := receiverAttempt(t, func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusTooManyRequests)
	})
	if result.Kind != "retry" || result.Data != "60" {
		t.Fatal("受信再開が予約されない", result)
	}
}

func TestLimitedUpgrade(t *testing.T) {
	result := receiverAttempt(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.Method == http.MethodPost {
			_, _ = writer.Write([]byte(`{"nonce":"12345678-1234-4234-9234-123456789012"}`))

			return
		}

		writer.Header().Set("Retry-After", "95")
		writer.WriteHeader(http.StatusTooManyRequests)
	})
	if result.Kind != "retry" || result.Data != "95" {
		t.Fatal("指定された待ち時間で再開されない", result)
	}
}

func TestLimitedViewer(t *testing.T) {
	link := connection{}
	reason := link.limited(&http.Response{})

	client := New("https://example.org/")
	if client.waitRetry(t.Context(), retryAttempt{link: &link, flow: session.New(false), reason: reason, notify: func(string, string) { t.Fatal("発信が再送された") }}) {
		t.Fatal("操作側の要求を再送した")
	}
}

func TestLimitedOnline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const id = "12345678-1234-1234-1234-123456789012"
		link := &connection{receiver: &Receiver{}, host: true, id: id}
		client := &Client{active: link}
		reason := link.limited(&http.Response{})
		begin := time.Now()

		resumed := client.waitRetry(t.Context(), retryAttempt{link: link, flow: session.New(true), reason: reason, notify: func(string, string) {
			client.Handle(`{"ID":"12345678-1234-1234-1234-123456789012","Action":"online"}`, Window{})
		}})
		if !resumed || time.Since(begin) != time.Minute {
			t.Fatal("回線復帰で制限期間が変わった", time.Since(begin))
		}
	})
}

func TestStopLimited(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		link := &connection{receiver: &Receiver{}, host: true, cancel: cancel}
		client := &Client{active: link}
		reason := link.limited(&http.Response{})
		begin := time.Now()

		resumed := client.waitRetry(ctx, retryAttempt{link: link, flow: session.New(true), reason: reason, notify: func(string, string) {
			client.SetPaused(true)
		}})
		if resumed || time.Since(begin) != 0 {
			t.Fatal("受信停止後も予約が残った")
		}
	})
}

func TestLimitedDate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		time.Sleep(100 * time.Millisecond)
		link := connection{receiver: &Receiver{}}
		response := http.Response{Header: make(http.Header)}
		response.Header.Set("Retry-After", time.Now().UTC().Add(90*time.Second).Format(http.TimeFormat))
		link.limited(&response)

		if link.retryAfter != 90*time.Second {
			t.Fatal("再開時刻までの待ち時間", link.retryAfter)
		}
	})
}

func TestLimitedLogin(t *testing.T) {
	link := connection{host: true, verify: true}
	reason := link.limited(&http.Response{})

	client := New("https://example.org/")
	if client.waitRetry(t.Context(), retryAttempt{link: &link, flow: session.New(true), reason: reason, notify: func(string, string) { t.Fatal("本人確認を繰り返した") }}) {
		t.Fatal("端末鍵での受付以外を再試行した")
	}
}
