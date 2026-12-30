package projection

import (
	"image"
	"testing"
	"testing/synctest"
)

func encoding() Format {
	return Format{Size: image.Pt(1080, 1920), FPS: 30, BPS: 4000000}
}

func TestUnsupported(t *testing.T) {
	if prepared(t).SelectAV1(encoding()) {
		t.Fatal("初期化前にハードウェアが選択された")
	}
}

func begin(t *testing.T) (*Stream, <-chan bool) {
	t.Helper()
	stream := prepared(t)
	stream.Offer()

	if !stream.SelectAV1(encoding()) {
		t.Fatal("AV1を選択できない")
	}

	done := make(chan bool, 1)
	go func() { done <- stream.Start(t.Context()) }()
	synctest.Wait()

	return stream, done
}

func compressedStream(t *testing.T) *Stream {
	t.Helper()
	stream, done := begin(t)
	stream.PublishEncoded(Packet{Revision: stream.Settings().Revision, Data: []byte{1}, Key: true})

	if !<-done {
		t.Fatal("開始失敗")
	}

	return stream
}

func TestFirstKey(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stream, done := begin(t)
		stream.PublishEncoded(Packet{Revision: stream.Settings().Revision, Data: []byte{1}})
		synctest.Wait()

		select {
		case <-done:
			t.Fatal("差分で開始")
		default:
			stream.Stop()
		}
	})
}

func TestOldSurface(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stream := compressedStream(t)
		previous := stream.Settings()
		next := encoding()
		next.Size = image.Pt(720, 1280)
		stream.Encoded(next)
		stream.PublishEncoded(Packet{Revision: previous.Revision, Data: []byte{3}, Key: true})

		if got := stream.Encoded(next); got == nil || len(got) != 0 {
			t.Fatal("変更前の映像を受理")
		}
	})
}

func TestOutputBuffer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stream := compressedStream(t)
		payload := []byte{4}
		stream.PublishEncoded(Packet{Revision: stream.Settings().Revision, Data: payload, Key: true})
		payload[0] = 0

		if got := stream.Encoded(encoding()); len(got) != 1 || got[0] != 4 {
			t.Fatal("解放済みの出力を参照")
		}
	})
}

func TestOverflow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stream := compressedStream(t)

		delta := Packet{Revision: stream.Settings().Revision, Data: []byte{2}}
		for range 4 {
			stream.PublishEncoded(delta)
		}

		if !stream.Settings().Refresh || len(stream.Encoded(encoding())) > 0 {
			t.Fatal("破棄した差分を再送")
		}
	})
}

func TestRateChange(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stream := compressedStream(t)
		plan := stream.Settings()
		next := encoding()
		next.BPS /= 2
		stream.Encoded(next)

		if updated := stream.Settings(); updated.Revision != plan.Revision || updated.BPS != next.BPS {
			t.Fatal("帯域変更で画面を再作成")
		}
	})
}
