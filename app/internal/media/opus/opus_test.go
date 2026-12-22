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

	dec := NewDecoder()
	if dec == nil {
		t.Fatal("デコーダーの初期化失敗")
	}

	defer dec.Close()

	var packet audio.Packet
	for i := range samples {
		binary.LittleEndian.PutUint16(packet[i*2:], uint16(int16(8000*math.Sin(2*math.Pi*1000*float64(i)/rate))))
	}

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

	crossings := 0
	prev := int16(0)

	for i := range samples {
		v := int16(binary.LittleEndian.Uint16(out[i*2:]))
		if prev <= 0 && v > 0 {
			crossings++
		}

		prev = v
	}

	if crossings != 10 {
		t.Fatalf("1kHzの10ms分が復元されていません: %d", crossings)
	}
}

func TestEmptyPayload(t *testing.T) {
	dec := NewDecoder()
	if dec == nil {
		t.Fatal("初期化失敗")
	}

	defer dec.Close()

	if _, ok := dec.Decode([]byte{}); ok {
		t.Fatal("空のRTPペイロードを受理しました")
	}
}
