//go:build windows && amd64

package input

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestFocusReady(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		waitFocus(func() bool { return true })

		if time.Since(start) != 0 {
			t.Fatal("前面になった後も待機しました")
		}
	})
}

func TestFocusDelay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const delay = 10 * time.Millisecond

		start := time.Now()
		waitFocus(func() bool { return time.Since(start) >= delay })

		if time.Since(start) != delay {
			t.Fatal("前面化の反映時刻に待機を終了できません")
		}
	})
}

func TestFocusLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const limit = 40 * time.Millisecond

		start := time.Now()
		waitFocus(func() bool { return false })

		if time.Since(start) != limit {
			t.Fatal("前面化されない場合の待機時間が異なります")
		}
	})
}
