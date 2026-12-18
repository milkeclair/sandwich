package host

import (
	"testing"
	"time"
)

func TestFastRate(t *testing.T) {
	v := video{codec: "H264"}
	if !v.setRate(60) || v.interval != time.Second/60 {
		t.Fatal(v.interval)
	}
}

func TestNormalRate(t *testing.T) {
	v := video{codec: "VP8"}
	v.setRate(60)
	if !v.setRate(30) || v.interval != time.Second/30 {
		t.Fatal(v.interval)
	}
}

func TestInvalidRate(t *testing.T) {
	v := video{codec: "H264"}
	v.setRate(30)
	if v.setRate(120) || v.interval != time.Second/30 {
		t.Fatal(v.interval)
	}
}
