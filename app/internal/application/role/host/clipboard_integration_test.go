//go:build integration && cgo && (windows || darwin || linux) && !android

package host

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/clipboard"
	"github.com/pion/webrtc/v4"
)

type clipBoard struct{ value string }

func (b *clipBoard) Text() (string, bool) { return b.value, true }

func (b *clipBoard) SetText(text string) bool { b.value = text; return true }

type clipPair struct {
	remote   *webrtc.DataChannel
	inbox    <-chan command
	received <-chan string
	local    *webrtc.DataChannel
}

func waitValue[T any](t *testing.T, ch <-chan T) T {
	t.Helper()

	select {
	case value := <-ch:
		return value
	case <-time.After(4 * time.Second):
		t.Fatal("テキスト転送がタイムアウト")
	}

	var empty T

	return empty
}

func connectBoards(t *testing.T) clipPair {
	t.Helper()
	sender, viewer := localPeer(t), localPeer(t)

	local, err := sender.CreateDataChannel("desktop", nil)
	if err != nil {
		t.Fatal(err)
	}

	_, cancel := context.WithCancelCause(t.Context())
	t.Cleanup(func() { cancel(nil) })
	events := listen(controlPath{conn: sender, channel: local}, cancel)
	received := make(chan string, 4)
	ready := make(chan *webrtc.DataChannel, 1)
	viewer.OnDataChannel(func(remote *webrtc.DataChannel) {
		remote.OnMessage(func(msg webrtc.DataChannelMessage) { received <- string(msg.Data) })
		remote.OnOpen(func() { ready <- remote })
	})

	exchange{from: sender, target: viewer}.openText(t)
	waitValue(t, events.opened)

	return clipPair{remote: waitValue(t, ready), inbox: events.incoming, received: received, local: local}
}

func TestClipboardLink(t *testing.T) {
	link := connectBoards(t)
	host := &clipBoard{value: "before"}
	guest := &clipBoard{value: "old"}
	mirror := clipboard.Start(guest)
	frames, target := link.confirm(t, host)
	host.value = "テスト@日本語"
	frames.text.publish(frameTarget{view: *target.view, channel: link.local})

	var reply struct{ Value string }
	if json.Unmarshal([]byte(waitValue(t, link.received)), &reply) != nil || !mirror.Receive(reply.Value) || guest.value != host.value {
		t.Fatal("送信側から届きません")
	}

	guest.value = "reply"

	raw, _ := json.Marshal(map[string]string{"kind": clipKind, "value": mirror.Changes()})
	if err := link.remote.SendText(string(raw)); err != nil {
		t.Fatal(err)
	}

	frames.command(waitValue(t, link.inbox), target)

	if host.value != guest.value {
		t.Fatal("操作側から届きません")
	}
}

func TestBeforeClipboard(t *testing.T) {
	host := &clipBoard{value: "local"}
	view := displays()
	frames := output{}
	frames.text.port = host

	var cmd command
	if !parseCommand([]byte(`{"kind":"clipboard","value":"QQ=="}`), &cmd) {
		t.Fatal("受信失敗")
	}

	frames.command(cmd, controls{view: &view})

	if host.value != "local" {
		t.Fatal("承認前に書き込んだ")
	}
}

func (pair exchange) openText(t *testing.T) {
	t.Helper()
	sender, viewer := pair.from, pair.target

	offer, err := sender.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}

	exchange{from: sender, target: viewer}.deliver(t, offer)

	answer, err := viewer.CreateAnswer(nil)
	if err != nil {
		t.Fatal(err)
	}

	exchange{from: viewer, target: sender}.deliver(t, answer)
}

func (link clipPair) confirm(t *testing.T, host *clipBoard) (*output, controls) {
	t.Helper()
	view := displays()
	target := controls{view: &view, screens: func() capture.Layout { return view.Layout }}
	frames := output{
		last: []byte{1},

		text: sharingText{port: host, channel: link.local},
	}

	if err := link.remote.SendText(`{"kind":"shown","sync":true}`); err != nil {
		t.Fatal(err)
	}

	frames.command(waitValue(t, link.inbox), target)

	if waitValue(t, link.received) != `{"clipboard":"start"}` {
		t.Fatal("開始通知がありません")
	}

	return &frames, target
}
