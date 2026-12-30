package viewer

import (
	"bytes"
	"strings"
	"testing"

	"github.com/pion/rtp"
	"github.com/pion/rtp/codecs"
	"github.com/pion/webrtc/v4"
)

func TestAV1Packets(t *testing.T) {
	frame := append([]byte{0x0a, 2, 0, 1, 0x32, 100}, bytes.Repeat([]byte{2}, 100)...)
	sender := rtp.NewPacketizer(40, 96, 1, &codecs.AV1Payloader{}, rtp.NewFixedSequencer(1), videoClock)

	builder := assemble(1, webrtc.MimeTypeAV1)
	for _, pkt := range sender.Packetize(frame, 3000) {
		builder.Push(pkt)
	}

	if sample := builder.Pop(); sample == nil || !bytes.Equal(sample.Data, frame) {
		t.Fatal(sample)
	}
}

func TestAV1DeltaFirst(t *testing.T) {
	builder := assemble(1, webrtc.MimeTypeAV1)
	builder.Push(&rtp.Packet{Marker: true, SequenceNumber: 1, Payload: []byte{0x10, 0x30, 1}})
	builder.Flush()

	if builder.Pop() != nil {
		t.Fatal("差分から復号を始めた")
	}
}

func TestUnsupportedAV1(t *testing.T) {
	codec := webrtc.RTPCodecParameters{MimeType: webrtc.MimeTypeAV1, ClockRate: videoClock}

	const supported = false
	if acceptedCodec(codec, supported) {
		t.Fatal("未対応の操作側でAV1を許可した")
	}
}

func TestAV1Answer(t *testing.T) {
	sender, receiver := loop(t), loop(t)
	if _, err := sender.AddTransceiverFromKind(webrtc.RTPCodecTypeVideo); err != nil {
		t.Fatal(err)
	}

	desc := webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: localOffer(t, sender)}
	if err := receiver.SetRemoteDescription(desc); err != nil {
		t.Fatal(err)
	}

	const supported = true

	if err := restrictVideo(receiver, supported); err != nil {
		t.Fatal(err)
	}

	answer, err := receiver.CreateAnswer(nil)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(answer.SDP, " AV1/90000") || !strings.Contains(answer.SDP, " VP9/90000") {
		t.Fatal("受信候補が不足している")
	}
}
