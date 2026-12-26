//go:build freerdp && cgo && freerdp_static

package rdp

import (
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/input"
)

func TestFineScrollUp(t *testing.T) {
	probe := interactive(t)
	probe.send(t, input.Event{Kind: "wheel", Code: "pixel", Y: 1})

	if got := probe.record.Mouse(); got[0] != 0x201 {
		t.Fatal(got)
	}
}

func TestFineScrollDown(t *testing.T) {
	probe := interactive(t)
	probe.send(t, input.Event{Kind: "wheel", Code: "pixel", Y: -1})

	if got := probe.record.Mouse(); got[0] != 0x3ff {
		t.Fatal(got)
	}
}

func TestLargeScroll(t *testing.T) {
	probe := interactive(t)
	before := probe.record.Mouse()
	probe.send(t, input.Event{Kind: "wheel", Code: "pixel", Y: 121})

	if got := probe.record.Mouse(); got != before {
		t.Fatal("上限を超えるスクロールを送りました", got)
	}
}

func TestUnmarkedScroll(t *testing.T) {
	probe := interactive(t)
	before := probe.record.Mouse()
	probe.send(t, input.Event{Kind: "wheel", Y: 1})

	if got := probe.record.Mouse(); got != before {
		t.Fatal("細かいスクロールの指定なしに1段未満の値を送りました", got)
	}
}
