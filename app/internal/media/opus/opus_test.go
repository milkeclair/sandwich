package opus

import (
	"encoding/binary"
	"math"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/media/audio"
)

func TestTone(t *testing.T) {
	enc := NewEncoder()
	if enc == nil {
		t.Fatal("エンコーダーの初期化失敗")
	}

	defer enc.Close()

	dec := testDecoder(t)
	packet := tone(t)
	var out audio.Packet

	for range 4 {
		encodedAudio := enc.Encode(packet)
		if len(encodedAudio) == 0 {
			t.Fatal("圧縮失敗")
		}

		var ok bool

		out, ok = dec.Decode(encodedAudio)
		if !ok {
			t.Fatal("復号失敗")
		}
	}

	crossings := rising(t, out)
	if crossings != 10 {
		t.Fatalf("1kHzの10ms分が復元されていません: %d", crossings)
	}
}

func TestEmptyPayload(t *testing.T) {
	dec := testDecoder(t)

	if _, ok := dec.Decode([]byte{}); ok {
		t.Fatal("空のRTPペイロードを受理しました")
	}
}

func tone(t *testing.T) audio.Packet {
	t.Helper()
	var packet audio.Packet

	for i := range samples {
		sample := int16(8000 * math.Sin(2*math.Pi*1000*float64(i)/rate))
		if _, err := binary.Encode(packet[i*2:], binary.LittleEndian, sample); err != nil {
			t.Fatal(err)
		}
	}

	return packet
}

func rising(t *testing.T, out audio.Packet) int {
	t.Helper()
	crossings := 0
	prev := int16(0)

	for i := range samples {
		var sample int16
		if _, err := binary.Decode(out[i*2:], binary.LittleEndian, &sample); err != nil {
			t.Fatal(err)
		}

		if prev <= 0 && sample > 0 {
			crossings++
		}

		prev = sample
	}

	return crossings
}

func testDecoder(t *testing.T) *Decoder {
	t.Helper()

	dec := NewDecoder()
	if dec == nil {
		t.Fatal("初期化失敗")
	}

	t.Cleanup(dec.Close)

	return dec
}

func TestLostPacket(t *testing.T) {
	dec := testDecoder(t)
	if _, ok := dec.Decode(nil); !ok {
		t.Fatal("欠落したパケットを補えません")
	}
}

func TestLargePacket(t *testing.T) {
	dec := testDecoder(t)
	if _, ok := dec.Decode(make([]byte, maxBytes+1)); ok {
		t.Fatal("上限を超えるパケットを受理しました")
	}
}
