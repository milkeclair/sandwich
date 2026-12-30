package host

import (
	"image"
	"slices"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

func TestLeftEdge(t *testing.T) {
	view := displays()
	want := []edge{{Side: "left", Screen: 1, Span: 1080, Length: 1080}}

	if got := view.edges(); !slices.Equal(got, want) {
		t.Fatal(got)
	}
}

func TestSplitEdge(t *testing.T) {
	view := selection{Layout: capture.Layout{
		{Bounds: image.Rect(-100, 0, 0, 200)},
		{Bounds: image.Rect(0, 80, 100, 250)},
		{Bounds: image.Rect(0, -20, 100, 80)},
	}}
	want := []edge{{Side: "right", Screen: 1, Span: 200, Offset: 80, Length: 170}, {Side: "right", Screen: 2, Span: 200, Offset: -20, Length: 100}}

	if got := view.edges(); !slices.Equal(got, want) {
		t.Fatal(got)
	}
}

func TestVerticalEdges(t *testing.T) {
	view := selection{Index: 1, Layout: capture.Layout{
		{Bounds: image.Rect(-20, -50, 80, 0)},
		{Bounds: image.Rect(0, 0, 200, 100)},
		{Bounds: image.Rect(10, 100, 90, 160)},
	}}
	want := []edge{{Side: "top", Screen: 0, Span: 200, Offset: -20, Length: 100}, {Side: "bottom", Screen: 2, Span: 200, Offset: 10, Length: 80}}

	if got := view.edges(); !slices.Equal(got, want) {
		t.Fatal(got)
	}
}

func TestNoEdge(t *testing.T) {
	view := selection{Layout: capture.Layout{
		{Bounds: image.Rect(0, 0, 100, 100)},
		{Bounds: image.Rect(100, 100, 200, 200)},
		{Bounds: image.Rect(117, 0, 217, 100)},
		{Bounds: image.Rect(0, 0, 100, 100)},
	}}
	if got := view.edges(); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestMonitorGap(t *testing.T) {
	view := selection{Index: 2, Layout: capture.Layout{
		{Bounds: image.Rect(0, 0, 1920, 1080)},
		{Bounds: image.Rect(8, -1080, 1928, 0)},
		{Bounds: image.Rect(1922, 9, 3842, 1089)},
		{Bounds: image.Rect(1928, -1071, 3848, 9)},
	}}
	want := edge{Side: "left", Screen: 0, Span: 1080, Offset: -9, Length: 1080}

	if !slices.Contains(view.edges(), want) {
		t.Fatal("2px離れた左の画面が見つかりません", view.edges())
	}
}

func TestGapLimit(t *testing.T) {
	left := image.Rect(-116, 0, -16, 100)
	right := image.Rect(0, 0, 100, 100)

	if adjacent(left, right) != "right" || adjacent(right, left) != "left" {
		t.Fatal("16pxの隙間を両側から渡れません")
	}
}

func TestVerticalGap(t *testing.T) {
	top := image.Rect(0, -103, 100, -3)
	bottom := image.Rect(0, 0, 100, 100)

	if adjacent(top, bottom) != "bottom" || adjacent(bottom, top) != "top" {
		t.Fatal("上下の隙間を両側から渡れません")
	}
}

func TestLocalScreens(t *testing.T) {
	local := image.Rect(0, 0, 1920, 1080)

	view := selection{Layout: capture.Layout{
		{ID: 1, Bounds: local, Portal: capture.Portal{Desktop: image.Rect(-1280, 0, 0, 720)}},
		{ID: 2, Bounds: local, Portal: capture.Portal{Desktop: image.Rect(0, 0, 1920, 1080)}},
	}}
	if got := view.edges(); len(got) != 1 || got[0].Side != "right" || got[0].Span != 720 {
		t.Fatal(got)
	}
}

func TestUnknownPlacement(t *testing.T) {
	view := selection{Layout: capture.Layout{
		{ID: 1, Bounds: image.Rect(0, 0, 100, 100), Portal: capture.Portal{Desktop: image.Rect(-100, 0, 0, 100)}},
		{ID: 2, Bounds: image.Rect(0, 0, 100, 100)},
	}}
	if got := view.edges(); len(got) != 0 {
		t.Fatal(got)
	}
}
