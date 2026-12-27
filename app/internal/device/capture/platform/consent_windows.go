//go:build windows && amd64 && cgo

package platform

import (
	"context"
	"image"
	"os"
	"runtime"
	"slices"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
)

// StreamPhysicalConsent captures only the confirmation window already pinned for the authorised logon.
// The callback receives borrowed BGRA pixels and the corresponding physical coordinates.
func StreamPhysicalConsent(ctx context.Context, consent *winconsole.ConsentDesktop, receive func(image.Rectangle, *image.RGBA) error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if consent == nil {
		return os.ErrPermission
	}

	if err := checkPhysicalSignIn(ctx, consent.Active, winconsole.PhysicalStopRequested); err != nil {
		return err
	}

	screens := Screens()
	desktops := make([]Desktop, len(screens))
	defer closeSecureDesktopScreens(desktops)

	const interval = 100 * time.Millisecond
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for ctx.Err() == nil {
		if err := captureConsentViewport(ctx, consent, screens, desktops, receive); err != nil {
			return err
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}

	return ctx.Err()
}

func captureConsentViewport(ctx context.Context, consent *winconsole.ConsentDesktop, screens capture.Layout, desktops []Desktop, receive func(image.Rectangle, *image.RGBA) error) error {
	if err := checkPhysicalSignIn(ctx, consent.Active, winconsole.PhysicalStopRequested); err != nil {
		return err
	}

	bounds, ok := consent.Bounds()
	if !ok {
		return os.ErrPermission
	}

	if !slices.Equal(screens, Screens()) {
		return os.ErrInvalid
	}

	frame := cropConsentFrame(bounds, screens, func(index int, screen capture.Display) *image.RGBA {
		if ctx.Err() != nil || !consent.Active() {
			return nil
		}

		return captureSecureDesktop(&desktops[index], screen)
	})
	if frame != nil {
		defer clear(frame.Pix)
	}

	if err := checkPhysicalSignIn(ctx, consent.Active, winconsole.PhysicalStopRequested); err != nil {
		return err
	}

	if current, ok := consent.Bounds(); !ok || current != bounds {
		return os.ErrPermission
	}

	if !slices.Equal(screens, Screens()) {
		return os.ErrInvalid
	}

	if frame == nil {
		return os.ErrNotExist
	}

	return receive(bounds, frame)
}

func captureSecureDesktop(desktop *Desktop, screen capture.Display) *image.RGBA {
	previous := desktop.pixels

	frame := desktop.BGRA(screen, screen.Bounds.Size())
	if previous != nil && previous != desktop.pixels {
		clear(previous.Pix)
	}

	return frame
}

func closeSecureDesktopScreens(desktops []Desktop) {
	for index := range desktops {
		desktop := &desktops[index]
		if desktop.pixels != nil {
			clear(desktop.pixels.Pix)
		}

		desktop.Close()
	}
}
