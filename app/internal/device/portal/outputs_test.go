//go:build linux && !android && cgo

package portal

import (
	"image"
	"slices"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

func TestOutputGrantCompatibility(t *testing.T) {
	for _, tokens := range [][]string{{"previous"}, {"first", "second"}} {
		saved := packOutputGrants(tokens)

		restored, valid := outputGrants(saved)
		if !valid || !slices.Equal(tokens, restored) {
			t.Fatalf("画面の許可リストを復元できない: %v", restored)
		}
	}

	if packOutputGrants([]string{"previous"}) != "previous" {
		t.Fatal("単一画面の保存形式を変えた")
	}

	if tokens, valid := outputGrants(`screens:["first",""]`); valid || tokens != nil {
		t.Fatal("空の復元情報を受け付けた")
	}
}

func TestPortalGroupKeepsApprovedOutputs(t *testing.T) {
	first := testOutput(10, "left")

	second := testOutput(20, "right")
	if !first.include(second) {
		t.Fatal("別の許可済み画面を追加できない")
	}

	if first.source(10) != first || first.source(20) != second {
		t.Fatal("許可元のセッションを区別していない")
	}

	if !slices.Equal(first.screens(), slices.Concat(first.layout, second.layout)) {
		t.Fatal("両画面を選択できない")
	}

	for _, rejected := range []*Session{testOutput(30, "right"), testOutput(20, "new"), testOutput(40, "")} {
		if first.include(rejected) || len(first.screens()) != 2 {
			t.Fatal("重複または出力を特定できない許可でレイアウトを変更した")
		}
	}
}

func testOutput(id uint32, name string) *Session {
	video := projection{
		layout:  capture.Layout{{ID: id, Bounds: image.Rect(0, 0, 640, 480)}},
		outputs: map[uint32]string{id: name},
	}

	return &Session{projection: video}
}
