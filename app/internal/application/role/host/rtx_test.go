package host

import (
	"testing"

	"github.com/pion/interceptor"
	"github.com/pion/rtp"
	"github.com/pion/webrtc/v4"
)

func TestRepairType(t *testing.T) {
	formats := []webrtc.RTPCodecParameters{
		{RTPCodecCapability: webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeRTX, SDPFmtpLine: "apt=98"}, PayloadType: 99},
		{RTPCodecCapability: webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeRTX, SDPFmtpLine: "apt=110;rtx-time=200"}, PayloadType: 111},
	}
	if got := repairType(110, formats); got != 111 {
		t.Fatal(got)
	}
}

func TestMissingRepair(t *testing.T) {
	formats := []webrtc.RTPCodecParameters{
		{RTPCodecCapability: webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeRTX, SDPFmtpLine: "apt=98"}, PayloadType: 99},
	}
	if got := repairType(45, formats); got != 0 {
		t.Fatal(got)
	}
}

func (r *repairs) repairPacket(t *testing.T, h *rtp.Header) uint8 {
	t.Helper()
	var result uint8
	next := interceptor.RTPWriterFunc(func(header *rtp.Header, _ []byte, _ interceptor.Attributes) (int, error) {
		result = header.PayloadType
		return 1, nil
	})
	stream := interceptor.StreamInfo{SSRCRetransmission: 2, PayloadTypeRetransmission: 99}
	if _, err := r.BindLocalStream(&stream, next).Write(h, nil, nil); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestAV1Repair(t *testing.T) {
	r := new(repairs)
	r.types.Store(uint32(2), uint8(46))
	if got := r.repairPacket(t, &rtp.Header{SSRC: 2, PayloadType: 99}); got != 46 {
		t.Fatal(got)
	}
}

func TestRepairIsolation(t *testing.T) {
	r := new(repairs)
	r.types.Store(uint32(3), uint8(46))
	if got := r.repairPacket(t, &rtp.Header{SSRC: 2, PayloadType: 99}); got != 99 {
		t.Fatal(got)
	}
}

func TestOriginalPacket(t *testing.T) {
	r := new(repairs)
	r.types.Store(uint32(2), uint8(46))
	if got := r.repairPacket(t, &rtp.Header{SSRC: 1, PayloadType: 45}); got != 45 {
		t.Fatal(got)
	}
}

func TestUnnegotiatedRepair(t *testing.T) {
	r := new(repairs)
	r.types.Store(uint32(2), uint8(0))
	if got := r.repairPacket(t, &rtp.Header{SSRC: 2, PayloadType: 99}); got != 0 {
		t.Fatal(got)
	}
}
