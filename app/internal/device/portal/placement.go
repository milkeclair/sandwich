//go:build linux && !android && cgo

package portal

import (
	"context"
	"encoding/json"
	"image"
	"math"
	"os/exec"
	"slices"
	"time"

	"github.com/godbus/dbus/v5"
)

type origin struct{ X, Y int32 }

func placement(value dbus.Variant, bounds image.Rectangle) image.Rectangle {
	var point origin
	if value.Value() == nil || value.Store(&point) != nil {
		return image.Rectangle{}
	}

	return bounds.Add(image.Pt(int(point.X), int(point.Y)))
}

type monitor struct {
	Name          string
	MirrorOf      string
	X, Y          int
	Width, Height int
	Scale         float64
	Transform     int
}

func monitors(parent context.Context) map[string]image.Rectangle {
	ctx, cancel := context.WithTimeout(parent, time.Second)
	defer cancel()

	raw, err := exec.CommandContext(ctx, "hyprctl", "-j", "monitors").Output()
	if err != nil {
		return nil
	}

	var outputs []monitor
	if json.Unmarshal(raw, &outputs) != nil {
		return nil
	}

	positions := make(map[string]image.Rectangle, len(outputs))
	for _, output := range outputs {
		if output.Name != "" && (output.MirrorOf == "" || output.MirrorOf == "none") {
			positions[output.Name] = output.bounds()
		}
	}

	return positions
}

func (m monitor) bounds() image.Rectangle {
	if m.Scale <= 0 || m.Width <= 0 || m.Height <= 0 {
		return image.Rectangle{}
	}

	width, height := m.Width, m.Height
	if m.Transform%2 != 0 {
		width, height = height, width
	}

	size := image.Pt(int(math.Round(float64(width)/m.Scale)), int(math.Round(float64(height)/m.Scale)))

	return image.Rectangle{Max: size}.Add(image.Pt(m.X, m.Y))
}

// 画面の並びだけに論理座標を使う。キャプチャと入力は各出力の原点から測る。
func (s *Session) place(positions map[string]image.Rectangle) {
	for index, display := range s.layout {
		if bounds := positions[s.outputs[display.ID]]; !bounds.Empty() {
			s.layout[index].Desktop = bounds
		}
	}

	if len(s.extra) == 0 {
		return
	}

	s.all = slices.Clone(s.layout)
	for _, other := range s.extra {
		other.place(positions)
		s.all = append(s.all, other.layout...)
	}
}
