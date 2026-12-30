//go:build linux && !android && cgo

package portal

import (
	"context"
	"image"
	"os"
	"slices"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

type node struct {
	ID    uint32
	Props options
}
type size struct{ W, H int32 }

// ポータルの座標はノードごとに独立している。デスクトップ上の位置を加算すると二重にずれる。

func displays(value dbus.Variant) capture.Layout {
	var nodes []node
	if value.Value() == nil || value.Store(&nodes) != nil {
		return nil
	}

	var layout capture.Layout

	seen := map[uint32]bool{}
	for _, item := range nodes {
		if item.ID == 0 || seen[item.ID] {
			return nil
		}

		seen[item.ID] = true

		dimensions, ok := item.Props["logical_size"]
		if !ok {
			dimensions = item.Props["size"]
		}

		var dims size
		if dimensions.Value() == nil || dimensions.Store(&dims) != nil || dims.W <= 0 || dims.H <= 0 || dims.W > 8192 || dims.H > 8192 {
			return nil
		}

		bounds := image.Rect(0, 0, int(dims.W), int(dims.H))
		layout = append(layout, capture.Display{ID: item.ID, Bounds: bounds, Portal: capture.Portal{Desktop: placement(item.Props["position"], bounds)}})
	}

	return layout
}

func (s *Session) selectStream(parent context.Context, display capture.Display) bool {
	if !slices.Contains(s.layout, display) {
		return false
	}

	if s.video != nil {
		if display == s.monitor {
			return true
		}

		s.closeVideo()
	}

	ctx, cancel := context.WithTimeout(parent, time.Second)
	defer cancel()
	s.monitor = display

	var descriptor dbus.UnixFD
	if s.desktop.CallWithContext(ctx, cast+"OpenPipeWireRemote", 0, s.handle, options{}).Store(&descriptor) != nil || descriptor < 0 {
		return false
	}

	file := os.NewFile(uintptr(descriptor), "portal")
	if file == nil {
		return false
	}

	defer func() { _ = file.Close() }()
	s.video = openStream(int(descriptor), s.monitor)

	return s.video != nil
}
