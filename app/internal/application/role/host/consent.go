package host

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/jpeg"
	"io"
	"os"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/milkeclair/sandwich/app/internal/application/consoleagent"
	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/pion/webrtc/v4"
)

type consentSwitch struct {
	ready, lost atomic.Bool
	resume      bool
	pause       context.CancelFunc
}

func (change *consentSwitch) desktopLost() bool {
	if !change.ready.Load() {
		return false
	}

	change.lost.Store(true)
	change.pause()

	return true
}

func showConsent(parent context.Context, consent *consoleagent.ShareConsent, stream streaming) (string, bool) {
	const maxDuration = 3 * time.Minute
	ctx, cancel := context.WithTimeout(parent, maxDuration)
	defer cancel()
	const startTimeout = 12 * time.Second
	timer := time.AfterFunc(startTimeout, cancel)
	defer timer.Stop()

	local, err := consent.Open()
	if err != nil {
		return "Windows の UAC 確認画面を取得できませんでした。", false
	}

	defer func() { _ = local.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = local.Close() })
	defer stop()

	return publishConsent(ctx, local, stream, timer)
}

func publishConsent(ctx context.Context, local io.ReadWriteCloser, stream streaming, timer *time.Timer) (string, bool) {
	publisher := consentPublisher{channel: stream.channel, control: consentControl{id: uuid.NewString()}}
	defer publisher.clear()

	for ctx.Err() == nil {
		if err := publisher.read(local); err != nil {
			if publisher.control.sent > 0 {
				return end, ctx.Err() == nil && publisher.control.shown > 0 && consentClosed(err)
			}

			return "Windows の UAC 確認画面を取得できませんでした。", false
		}

		if err := publisher.control.forward(ctx, local, stream.incoming); err != nil {
			return end, ctx.Err() == nil && publisher.control.shown > 0 && consentClosed(err)
		}

		if stream.channel.BufferedAmount() > maxBuffer {
			continue
		}

		if err := publisher.send(ctx); err != nil {
			break
		}

		timer.Stop()
	}

	return end, false
}

func consentClosed(err error) bool {
	return errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, os.ErrClosed) || errors.Is(err, os.ErrPermission)
}

type consentPublisher struct {
	channel *webrtc.DataChannel
	display capture.Display
	frame   image.RGBA
	encoded bytes.Buffer
	control consentControl
}

func (publisher *consentPublisher) read(local io.Reader) error {
	display, err := capture.ReadLocalFrame(local, &publisher.frame)
	if err != nil {
		return err
	}

	if display.ID != 0 || (publisher.display != (capture.Display{}) && publisher.display != display) {
		return os.ErrInvalid
	}

	publisher.display = display

	for i := 0; i < len(publisher.frame.Pix); i += 4 {
		pixels := publisher.frame.Pix[i : i+4]
		pixels[0], pixels[2] = pixels[2], pixels[0]
		pixels[3] = 255
	}

	return nil
}

func (publisher *consentPublisher) send(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	clear(publisher.encoded.Bytes())
	publisher.encoded.Reset()

	if err := publisher.encode(); err != nil {
		return err
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	size := publisher.frame.Rect.Size()
	next := publisher.control.sent + 1

	header, _ := json.Marshal(struct {
		ID           string `json:"consentID"`
		Consent      int    `json:"consent"`
		Width        int    `json:"width"`
		Height       int    `json:"height"`
		Size         int    `json:"size"`
		ConsentFrame uint32 `json:"consentFrame"`
	}{ID: publisher.control.id, Consent: 1, Width: size.X, Height: size.Y, Size: publisher.encoded.Len(), ConsentFrame: next})
	if err := publisher.channel.SendText(string(header)); err != nil {
		return err
	}

	if err := sendConsentChunks(ctx, publisher.channel, publisher.encoded.Bytes()); err != nil {
		return err
	}

	publisher.control.sent = next

	return nil
}

func (publisher *consentPublisher) encode() error {
	const quality = 85
	if err := jpeg.Encode(&publisher.encoded, &publisher.frame, &jpeg.Options{Quality: quality}); err != nil {
		return err
	}

	const maxConsentFrame = 4 << 20
	if publisher.encoded.Len() > maxConsentFrame {
		return os.ErrInvalid
	}

	return nil
}

func sendConsentChunks(ctx context.Context, channel *webrtc.DataChannel, data []byte) error {
	for len(data) != 0 {
		if err := ctx.Err(); err != nil {
			return err
		}

		n := min(len(data), chunkSize)
		if err := channel.Send(data[:n]); err != nil {
			return err
		}

		data = data[n:]
	}

	return nil
}

func (publisher *consentPublisher) clear() {
	clear(publisher.frame.Pix[:cap(publisher.frame.Pix)])
	clear(publisher.encoded.Bytes())
}
