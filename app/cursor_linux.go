//go:build linux && !android && cgo

package main

import (
	"context"
	"encoding/json"
	"image"
	"os"
	"os/exec"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type focusedWindow struct {
	PID  int
	At   [2]int
	Size [2]int
}

func (point cursorPoint) position(window focusedWindow, cursor image.Point) (image.Point, bool) {
	if window.PID != os.Getpid() || !point.inside() {
		return image.Point{}, false
	}

	offset := image.Pt(window.At[0], window.At[1])
	width, height := window.Size[0], window.Size[1]

	bounds := image.Rectangle{Min: offset, Max: offset.Add(image.Pt(width, height))}
	if !cursor.In(bounds) {
		return image.Point{}, false
	}

	destination := offset.Add(image.Pt(int(point.X*float64(width)), int(point.Y*float64(height))))

	return destination, destination.In(bounds)
}

func (point cursorPoint) move(win application.Window) {
	if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") == "" {
		return
	}

	go func() {
		const timeout = 250 * time.Millisecond
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()

		target, ok := point.destination(ctx)
		if !ok || !win.IsFocused() {
			return
		}

		_ = exec.CommandContext(ctx, "hyprctl", "dispatch", "movecursor", strconv.Itoa(target.X), strconv.Itoa(target.Y)).Run()
	}()
}

func (point cursorPoint) destination(ctx context.Context) (image.Point, bool) {
	var cursor image.Point

	raw, err := exec.CommandContext(ctx, "hyprctl", "-j", "cursorpos").Output()
	if err != nil || json.Unmarshal(raw, &cursor) != nil {
		return image.Point{}, false
	}

	var window focusedWindow

	raw, err = exec.CommandContext(ctx, "hyprctl", "-j", "activewindow").Output()
	if err != nil || json.Unmarshal(raw, &window) != nil {
		return image.Point{}, false
	}

	return point.position(window, cursor)
}
