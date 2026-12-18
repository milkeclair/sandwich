package projection

import (
	"testing"
	"testing/synctest"
)

func prepared(t *testing.T) *Stream {
	t.Helper()
	s := new(Stream)
	if !s.Prepare(1, 2) {
		t.Fatal("画面の登録に失敗")
	}
	return s
}

func TestBeforeStart(t *testing.T) {
	stream := prepared(t)
	if stream.Publish(make([]byte, 8), 4) {
		t.Fatal("接続前に映像を受理")
	}
}

func TestRevoked(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stream := prepared(t)
		done := make(chan bool, 1)
		go func() { done <- stream.Start(t.Context()) }()
		synctest.Wait()
		stream.Stop()
		if <-done {
			t.Fatal("許可取り消し後に開始")
		}
	})
}

func active(t *testing.T) *Stream {
	t.Helper()
	s := prepared(t)
	done := make(chan bool, 1)
	go func() { done <- s.Start(t.Context()) }()
	synctest.Wait()
	if !s.Publish([]byte{1, 2, 3, 4, 0, 0, 0, 0, 5, 6, 7, 8}, 8) || !<-done {
		t.Fatal("画面共有を開始できない")
	}
	return s
}
func TestStride(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := active(t)
		defer s.Stop()
		if s.Frame(s.Screens()[0]).Pix[4] != 5 {
			t.Fatal("行末の余白が混入")
		}
	})
}
func TestLatest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := active(t)
		defer s.Stop()
		d := s.Screens()[0]
		s.Frame(d)
		s.Publish([]byte{9, 0, 0, 0, 0, 0, 0, 0}, 4)
		s.Publish([]byte{10, 0, 0, 0, 0, 0, 0, 0}, 4)
		s.Frame(d)
		if s.Frame(d).Pix[0] != 10 {
			t.Fatal("静止中に古い画面が再表示された")
		}
	})
}
func TestReading(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := active(t)
		defer s.Stop()
		frame := s.Frame(s.Screens()[0])
		s.Publish(make([]byte, 8), 4)
		if frame.Pix[0] != 1 {
			t.Fatal("圧縮中の画面を書き換えた")
		}
	})
}
func TestShortBuffer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := active(t)
		defer s.Stop()
		if s.Publish(make([]byte, 7), 4) {
			t.Fatal("不完全な画像を受理")
		}
	})
}
func TestStoppedFrame(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := active(t)
		d := s.Screens()[0]
		s.Stop()
		if s.Frame(d) != nil {
			t.Fatal("共有停止後に画像を返した")
		}
	})
}
