package host

import (
	"testing"

	"github.com/milkeclair/sandwich/app/internal/media/audio"
)

func TestAudioRoundTrip(t *testing.T) {
	// 片道35msでは、最初の受信確認が届く前に最低7個を送信する。
	if !audioReady(7 * audio.Size) {
		t.Fatal("応答を待つだけで次の音が欠けます")
	}
}

func TestAudioBacklog(t *testing.T) {
	if audioReady(16 * audio.Size) {
		t.Fatal("確認が止まったときも音声を送り続けます")
	}
}
