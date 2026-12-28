//go:build windows && amd64 && cgo && integration

package host

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"os"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/application/consoleagent"
	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/signininput"
)

const consentTestShare = "12345678-1234-1234-1234-123456789012"

type consentTestRelay struct{ net.Conn }

func (relay consentTestRelay) Open(ctx context.Context, share string) (io.ReadWriteCloser, error) {
	if ctx.Err() != nil || share != consentTestShare {
		return nil, os.ErrPermission
	}

	return relay.Conn, nil
}

type cycleEnding uint8

const (
	promptClosed cycleEnding = iota
	localStop
)

type consentCycle struct {
	ctx    context.Context
	link   clipPair
	worker net.Conn
	closed <-chan bool
	ending cycleEnding
}

func TestConsentCycle(t *testing.T) {
	t.Run("closed window", func(t *testing.T) { checkConsentCycle(t, promptClosed) })
	t.Run("local stop", func(t *testing.T) { checkConsentCycle(t, localStop) })
}

func checkConsentCycle(t *testing.T, ending cycleEnding) {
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

	cycle := consentCycle{ctx: ctx, link: link, worker: worker, closed: closed, ending: ending}
	prompt := cycle.readPrompt(t)
	cycle.confirmInput(t, prompt)
	cycle.finish(t)
}

func (cycle consentCycle) finish(t *testing.T) {
	t.Helper()

	worker, closed := cycle.worker, cycle.closed
	stopped := cycle.ending == localStop

	if stopped {
		if err := capture.WriteLocalStop(worker); err != nil {
			t.Fatal(err)
		}
	}

	if err := worker.Close(); err != nil {
		t.Fatal(err)
	}

	if resumed := waitValue(t, closed); resumed == stopped {
		t.Fatalf("unexpected UAC return: local stop=%t resumed=%t", stopped, resumed)
	}

	if !stopped {
		cycle.confirmReturn(t)
	}
}

type consentPrompt struct {
	ConsentID    string
	ConsentFrame uint32
	Size         int
}

func (cycle consentCycle) readPrompt(t *testing.T) consentPrompt {
	t.Helper()

	worker, link := cycle.worker, cycle.link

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

func (cycle consentCycle) confirmInput(t *testing.T, prompt consentPrompt) {
	t.Helper()

	worker := cycle.worker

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
	cycle.sendCommands(t, commands)
	writeConsentFrame(t, worker)

	action, err := signininput.Read(worker)
	if err != nil || action != correct.ConsentAction {
		t.Fatalf("unexpected input relayed to the worker: %+v, %v", action, err)
	}
}

func (cycle consentCycle) confirmReturn(t *testing.T) {
	t.Helper()

	ctx, link := cycle.ctx, cycle.link

	const generation = 2
	position := coordinates{Screen: 1, Generation: generation}
	cycle.sendCommands(t, []command{
		{Kind: "consent-resumed", Screen: position.Screen, Generation: generation - 1},
		{Kind: "consent-resumed", coordinates: position},
	})

	if !waitResumeFrame(ctx, link.inbox, position) || len(link.inbox) != 0 {
		t.Fatal("did not require the new desktop generation before resuming")
	}
}
