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
		{Bounds: image.Rect(101, 0, 201, 100)},
		{Bounds: image.Rect(0, 0, 100, 100)},
	}}
	if got := view.edges(); len(got) != 0 {
		t.Fatal(got)
	}
}
