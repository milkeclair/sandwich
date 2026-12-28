//go:build integration && cgo && (windows || darwin || linux) && !android

package host

import (
	"context"
	"encoding/json"
	"image"
	"io"
	"net"
	"os"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/application/consoleagent"
	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/transport/signininput"
)

const consentTestShare = "12345678-1234-1234-1234-123456789012"

type consentTestRelay struct{ net.Conn }

func (relay consentTestRelay) Open(ctx context.Context, share string) (io.ReadWriteCloser, error) {
	if ctx.Err() != nil || share != consentTestShare {
		return nil, os.ErrPermission
	}

	return relay.Conn, nil
}

func TestConsentCycleOverWebRTC(t *testing.T) {
	t.Run("closed window", func(t *testing.T) { checkConsentCycle(t, false) })
	t.Run("local stop", func(t *testing.T) { checkConsentCycle(t, true) })
}

func checkConsentCycle(t *testing.T, localStop bool) {
	t.Helper()

	const timeout = 5 * time.Second
	ctx, cancel := context.WithTimeout(t.Context(), timeout)
	defer cancel()
	link := connectBoards(t)
	host, worker := net.Pipe()
	defer func() { _ = worker.Close() }()
	consent := consoleagent.BindShareConsent(ctx, consentTestShare, consentTestRelay{host})
	defer consent.Close()

	closed := make(chan bool, 1)
	go func() {
		_, ready := showConsent(ctx, consent, streaming{channel: link.local, incoming: link.inbox})
		closed <- ready
	}()

	prompt := readConsentPrompt(t, worker, link)
	confirmConsentInput(t, ctx, link, worker, prompt)

	finishConsentCycle(t, ctx, link, worker, closed, localStop)
}

func finishConsentCycle(t *testing.T, ctx context.Context, link clipPair, worker net.Conn, closed <-chan bool, localStop bool) {
	t.Helper()

	if localStop {
		if err := capture.WriteLocalStop(worker); err != nil {
			t.Fatal(err)
		}
	}

	if err := worker.Close(); err != nil {
		t.Fatal(err)
	}

	if resumed := waitValue(t, closed); resumed == localStop {
		t.Fatalf("unexpected UAC return: local stop=%t resumed=%t", localStop, resumed)
	}

	if !localStop {
		confirmConsentReturn(t, ctx, link)
	}
}

type consentPrompt struct {
	ConsentID    string
	ConsentFrame uint32
	Size         int
}

func readConsentPrompt(t *testing.T, worker net.Conn, link clipPair) consentPrompt {
	t.Helper()

	writeConsentFrame(t, worker)
	raw := waitValue(t, link.received)

	var prompt consentPrompt
	if json.Unmarshal([]byte(raw), &prompt) != nil || prompt.ConsentID == "" || prompt.ConsentFrame == 0 {
		t.Fatalf("invalid prompt metadata: %s", raw)
	}

	if picture := waitValue(t, link.received); len(picture) != prompt.Size {
		t.Fatal("received a different prompt than the metadata described")
	}

	return prompt
}

func confirmConsentInput(t *testing.T, ctx context.Context, link clipPair, worker net.Conn, prompt consentPrompt) {
	t.Helper()

	correct := consentCommand{ConsentID: prompt.ConsentID, ConsentFrame: prompt.ConsentFrame, ConsentAction: signininput.Action{Kind: "key", Code: "Tab"}}
	unconfirmed := correct
	unconfirmed.ConsentAction.Code = "Enter"
	old := unconfirmed
	old.ConsentID = "closed-prompt"

	commands := []command{
		{Kind: "consent-input", consentCommand: unconfirmed},
		{Kind: "consent-shown", consentCommand: correct},
		{Kind: "consent-input", consentCommand: old},
		{Kind: "consent-input", consentCommand: correct},
	}
	sendConsentCommands(t, ctx, link, commands)
	writeConsentFrame(t, worker)

	action, err := signininput.Read(worker)
	if err != nil || action != correct.ConsentAction {
		t.Fatalf("unexpected input relayed to the worker: %+v, %v", action, err)
	}
}

func confirmConsentReturn(t *testing.T, ctx context.Context, link clipPair) {
	t.Helper()

	const generation = 2
	position := coordinates{Screen: 1, Generation: generation}
	sendConsentCommands(t, ctx, link, []command{
		{Kind: "consent-resumed", Screen: position.Screen, Generation: generation - 1},
		{Kind: "consent-resumed", coordinates: position},
	})

	if !waitResumeFrame(ctx, link.inbox, position) || len(link.inbox) != 0 {
		t.Fatal("did not require the new desktop generation before resuming")
	}
}

func sendConsentCommands(t *testing.T, ctx context.Context, link clipPair, commands []command) {
	t.Helper()

	for _, cmd := range commands {
		raw, err := json.Marshal(cmd)
		if err != nil {
			t.Fatal(err)
		}

		if err := link.remote.SendText(string(raw)); err != nil {
			t.Fatal(err)
		}
	}

	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()

	for len(link.inbox) < len(commands) {
		select {
		case <-ctx.Done():
			t.Fatal("timed out waiting for WebRTC commands")
		case <-ticker.C:
		}
	}
}

func writeConsentFrame(t *testing.T, worker net.Conn) {
	t.Helper()

	const timeout = 4 * time.Second
	if err := worker.SetDeadline(time.Now().Add(timeout)); err != nil {
		t.Fatal(err)
	}

	frame := consentFrame(t, capture.Display{Bounds: image.Rect(-8, 8, 0, 16)})
	if _, err := frame.WriteTo(worker); err != nil {
		t.Fatal(err)
	}
}
