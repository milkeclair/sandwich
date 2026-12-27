package signaling

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func receiverAttempt(t *testing.T, handler http.HandlerFunc) event {
	t.Helper()

	public, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	device := pairing.FromKey(public)
	srv := httptest.NewTLSServer(handler)
	defer srv.Close()
	app := WithVault(srv.URL+"/", &memory{ticket})
	defer app.Close()
	app.transport = srv.Client().Transport
	app.Receiver = func(context.Context) (*Receiver, error) {
		return &Receiver{Device: device, Sign: func(_ context.Context, nonce string) (string, error) {
			if nonce != "12345678-1234-4234-9234-123456789012" {
				return "", ErrAccess
			}

			return "signed", nil
		}}, nil
	}
	app.login = func(context.Context, string, func(string) error) (loginResult, error) {
		t.Error("受信再開に本人確認が要求された")

		return loginResult{}, ErrAccess
	}
	events := make(chan event, 8)
	app.Handle(`{"ID":"12345678-1234-1234-1234-123456789012","Action":"connect","Path":"/v2/host/`+device.ID+`"}`, Window{Reply: func(raw string) {
		var e event
		if json.Unmarshal([]byte(raw), &e) != nil {
			t.Error("不正なイベント")
		}

		events <- e
	}})

	return next(t, events)
}

func TestResumeHeaders(t *testing.T) {
	received := make(chan struct{}, 1)

	result := receiverAttempt(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/v2/resume" || request.Header.Get("Authorization") != "" || request.Header.Get("Cookie") != "" || request.Header.Get("X-Device-Key") == "" {
			t.Error("受信専用の送信先またはヘッダーが不正")
		}

		if request.Method == http.MethodPost {
			_, _ = writer.Write([]byte(`{"nonce":"12345678-1234-4234-9234-123456789012"}`))

			return
		}

		if request.Header.Get("X-Device-Signature") != "signed" || request.Header.Get("X-Device-Nonce") == "" {
			t.Error("再開の証明がない")
		}

		received <- struct{}{}
		writer.WriteHeader(http.StatusForbidden)
	})
	if len(received) != 1 {
		t.Fatal("署名付きの要求が届かない")
	}

	if result.Kind != "close" || result.Data != "denied" {
		t.Fatal(result)
	}
}

func TestResumeRedirect(t *testing.T) {
	result := receiverAttempt(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/v2/resume" {
			t.Error("転送先に端末情報を送信した")
		}

		http.Redirect(writer, request, "/cdn-cgi/access/login", http.StatusFound)
	})
	if result.Kind != "close" || result.Data != "denied" {
		t.Fatal(result)
	}
}

func TestResumeTarget(t *testing.T) {
	public, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	app := New("https://sandwich.example/")

	app.Receiver = func(context.Context) (*Receiver, error) {
		return &Receiver{Device: pairing.FromKey(public), Sign: func(context.Context, string) (string, error) { return "", nil }}, nil
	}
	if err := app.prepare(t.Context(), dialTarget{link: &connection{host: true}, path: "/v2/host/ABCD-EFGH-JKMN"}); err == nil {
		t.Fatal("別の端末IDによる受付を開始した")
	}
}

func TestResumeViewer(t *testing.T) {
	app := New("https://sandwich.example/")

	app.Receiver = func(context.Context) (*Receiver, error) {
		t.Fatal("操作側から受信用の鍵を要求した")

		return nil, ErrAccess
	}
	if err := app.prepare(t.Context(), dialTarget{link: &connection{}, path: "/v2/viewer/ABCD-EFGH-JKMN"}); err != nil {
		t.Fatal(err)
	}
}

func TestResumeInterrupted(t *testing.T) {
	result := receiverAttempt(t, func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Length", "48")
		_, _ = writer.Write([]byte(`{"nonce":"1234`))
	})
	if result.Kind != "retry" || result.Data != "1" {
		t.Fatalf("応答の途中で切断した後の通知 %v", result)
	}
}

func TestResumeMalformed(t *testing.T) {
	result := receiverAttempt(t, func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(`{"nonce":"1234`))
	})
	if result.Kind != "close" || result.Data != "denied" {
		t.Fatalf("不正な応答を受信した後の通知 %v", result)
	}
}

func TestResumeRequestTimeout(t *testing.T) {
	result := receiverAttempt(t, func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusRequestTimeout)
	})
	if result.Kind != "retry" || result.Data != "1" {
		t.Fatal("仲介先の受信タイムアウト後に受付を再試行できない", result)
	}
}

func TestResumeForbidden(t *testing.T) {
	result := receiverAttempt(t, func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusForbidden)
	})
	if result.Kind != "close" || result.Data != "denied" {
		t.Fatal("受信登録が拒否された後も受付を再試行する", result)
	}
}
