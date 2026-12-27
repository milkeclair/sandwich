package host

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/jpeg"
	"io"
	"os"
	"sync/atomic"
	"time"

	"github.com/milkeclair/sandwich/app/internal/application/consoleagent"
	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/pion/webrtc/v4"
)

type consentSwitch struct {
	ready, lost atomic.Bool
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

func showConsent(parent context.Context, consent *consoleagent.ShareConsent, stream streaming) string {
	const maxDuration = 3 * time.Minute
	ctx, cancel := context.WithTimeout(parent, maxDuration)
	defer cancel()
	stop := context.AfterFunc(ctx, consent.Close)
	defer stop()

	const startTimeout = 12 * time.Second
	timer := time.AfterFunc(startTimeout, cancel)
	defer timer.Stop()

	local, err := consent.Open()
	if err != nil {
		return "Windows の UAC 確認画面を取得できませんでした。"
	}
	defer local.Close()

	publisher := consentPublisher{channel: stream.channel}
	defer publisher.clear()
	for ctx.Err() == nil {
		if err := publisher.read(local); err != nil {
			if publisher.sent {
				break
			}
			return "Windows の UAC 確認画面を取得できませんでした。"
		}

		for range len(stream.incoming) {
			<-stream.incoming
		}

		if stream.channel.BufferedAmount() > maxBuffer {
			continue
		}
		if err := publisher.send(ctx); err != nil {
			break
		}
		timer.Stop()
	}

	return end
}

type consentPublisher struct {
	channel *webrtc.DataChannel
	display capture.Display
	frame   image.RGBA
	encoded bytes.Buffer
	sent    bool
}

func (publisher *consentPublisher) read(local io.Reader) error {
	display, err := capture.ReadLocalFrame(local, &publisher.frame)
	if err != nil {
		return err
	}
	if display.ID != 0 || (publisher.display != (capture.Display{}) && publisher.display != display) {
		return os.ErrPermission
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
	const quality = 85
	if err := jpeg.Encode(&publisher.encoded, &publisher.frame, &jpeg.Options{Quality: quality}); err != nil {
		return err
	}
	const maxConsentFrame = 4 << 20
	if publisher.encoded.Len() > maxConsentFrame {
		return os.ErrInvalid
	}

	if err := ctx.Err(); err != nil {
		return err
	}
	size := publisher.frame.Rect.Size()
	header, _ := json.Marshal(map[string]int{"consent": 1, "width": size.X, "height": size.Y, "size": publisher.encoded.Len()})
	if err := publisher.channel.SendText(string(header)); err != nil {
		return err
	}

	for data := publisher.encoded.Bytes(); len(data) != 0; {
		if err := ctx.Err(); err != nil {
			return err
		}
		n := min(len(data), chunkSize)
		if err := publisher.channel.Send(data[:n]); err != nil {
			return err
		}
		data = data[n:]
	}
	publisher.sent = true
	return nil
}

func (publisher *consentPublisher) clear() {
	clear(publisher.frame.Pix[:cap(publisher.frame.Pix)])
	clear(publisher.encoded.Bytes())
}
