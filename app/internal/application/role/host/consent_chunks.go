package host

import (
	"context"

	"github.com/pion/webrtc/v4"
)

func sendConsentChunks(ctx context.Context, channel *webrtc.DataChannel, encoded []byte) error {
	for len(encoded) != 0 {
		if err := ctx.Err(); err != nil {
			return err
		}

		n := min(len(encoded), chunkSize)
		if err := channel.Send(encoded[:n]); err != nil {
			return err
		}

		encoded = encoded[n:]
	}

	return nil
}

func (publisher *consentPublisher) clear() {
	clear(publisher.frame.Pix[:cap(publisher.frame.Pix)])
	clear(publisher.encoded.Bytes())
}
