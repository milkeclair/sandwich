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
	defer closeConsentScreens(desktops)

	ticker := time.NewTicker(100 * time.Millisecond)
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

	frame := cropConsentFrame(bounds, screens, func(i int, screen capture.Display) *image.RGBA {
		if ctx.Err() != nil || !consent.Active() {
			return nil
		}

		desktop := &desktops[i]
		previous := desktop.pixels

		image := desktop.BGRA(screen, screen.Bounds.Size())
		if previous != nil && previous != desktop.pixels {
			clear(previous.Pix)
		}

		return image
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

func closeConsentScreens(desktops []Desktop) {
	for i := range desktops {
		desktop := &desktops[i]
		if desktop.pixels != nil {
			clear(desktop.pixels.Pix)
		}

		desktop.Close()
	}
}
