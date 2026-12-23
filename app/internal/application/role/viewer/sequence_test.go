package viewer

import (
	"math"
	"testing"
)

func TestAudioWrap(t *testing.T) {
	var sequence audioSequence
	sequence.advance(math.MaxUint16)

	if gap, ok := sequence.advance(0); !ok || gap != 0 {
		t.Fatalf("連番一周後に欠落と判定しました %d %t", gap, ok)
	}
}

func TestLateAudio(t *testing.T) {
	var sequence audioSequence
	sequence.advance(8)

	if _, ok := sequence.advance(7); ok || sequence.next != 9 {
		t.Fatal("遅着した音声で再生位置が戻りました")
	}
}

func TestAudioGap(t *testing.T) {
	var sequence audioSequence
	sequence.advance(8)

	if gap, ok := sequence.advance(12); !ok || gap != 3 {
		t.Fatal("短い欠落を補えません", gap)
	}
}

func TestAudioPause(t *testing.T) {
	var sequence audioSequence
	sequence.advance(8)

	if gap, ok := sequence.advance(13); !ok || gap != 0 {
		t.Fatal("中断後の古い音声まで補っています", gap)
	}
}
