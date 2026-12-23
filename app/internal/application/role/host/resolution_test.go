package host

import (
	"slices"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/input"
)

func TestResizeFocus(t *testing.T) {
	view := displays()
	view.Generation = 1
	view.shown = true
	desk := desktop{screens: func() capture.Layout { return view.Layout }}
	src, _ := newSource()
	frames := output{video: &video{source: src}}

	var events inputLog
	apply := events.record

	if reason := frames.control(command{Kind: "select", Generation: 1, Limit: 720}, controls{view: &view, screens: desk.screens, apply: apply}); reason != "" {
		t.Fatal(reason)
	}

	frames.last = []byte{1}
	frames.control(command{Kind: "shown", Generation: 2}, controls{view: &view, screens: desk.screens, apply: apply})

	if slices.Contains(events.kinds(), "focus") {
		t.Fatal("同じモニターでフォーカスを移動")
	}

	if !view.shown || frames.size.limit != 720 {
		t.Fatal("縮小した画面で入力を再開できない")
	}
}

func TestInvalidLimit(t *testing.T) {
	view := displays()
	view.shown = true

	frames := output{}
	if frames.control(command{Kind: "select", Limit: 721}, controls{view: &view, screens: nil, apply: func(input.Event) {}}) != end {
		t.Fatal("未対応の解像度を受理")
	}
}
