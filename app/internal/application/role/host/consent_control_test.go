package host

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/transport/signininput"
)

type consentInputTestPipe struct {
	bytes.Buffer
	deadline time.Time
}

func (pipe *consentInputTestPipe) SetWriteDeadline(deadline time.Time) error {
	pipe.deadline = deadline

	return nil
}

func TestConsentInputRequiresShownFrame(t *testing.T) {
	control := consentControl{id: "current", sent: 2}
	var pipe consentInputTestPipe
	want := signininput.Action{Kind: "key", Code: "Tab"}
	input := func(id string, frame uint32) command {
		return command{Kind: "consent-input", ConsentID: id, ConsentFrame: frame, ConsentAction: want}
	}
	shown := func(id string, frame uint32) command {
		return command{Kind: "consent-shown", ConsentID: id, ConsentFrame: frame}
	}

	events := []command{
		input("current", 1),
		shown("previous", 1),
		shown("current", 3),
		input("current", 3),
		shown("current", 2),
		shown("current", 1),
		input("current", 1),
		input("previous", 2),
		input("current", 2),
	}

	queue := make(chan command, len(events))
	for _, cmd := range events {
		queue <- cmd
	}

	if err := control.forward(t.Context(), &pipe, queue); err != nil {
		t.Fatal(err)
	}

	got, err := signininput.Read(&pipe)
	if err != nil || got != want || pipe.Len() != 0 || pipe.deadline.IsZero() {
		t.Fatalf("表示済みの確認画面だけに制限した入力を送れなかった: %v, %v", got, err)
	}

	checkExpiredConsent(t, &control, &pipe, queue, shown("current", 2), input("current", 2))
}

func checkExpiredConsent(t *testing.T, control *consentControl, pipe *consentInputTestPipe, queue chan command, shown, input command) {
	t.Helper()

	control.shownUntil = time.Now().Add(-time.Second)
	queue <- shown
	queue <- input

	if err := control.forward(t.Context(), pipe, queue); err != nil || pipe.Len() != 0 {
		t.Fatal("期限切れの画像の再通知で操作を再開した", err)
	}

	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	queue <- input

	if err := control.forward(cancelled, pipe, queue); !errors.Is(err, context.Canceled) || pipe.Len() != 0 {
		t.Fatal("終了した確認画面へ入力した", err)
	}
}
