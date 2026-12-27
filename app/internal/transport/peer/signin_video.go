package peer

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

const (
	signInTrackID  = "screen-0"
	signInStreamID = "desktop-0"
	signInProfile  = "profile-id=0"
)

const signInVideoClock = 90000

type signInVideo struct {
	sender    *webrtc.TrackLocalStaticSample
	receiver  chan *webrtc.TrackRemote
	completed atomic.Bool
	notifying atomic.Bool
	control   sync.Mutex
	ack       chan struct{}
}

func (link *Link) offerSignInVideo() error {
	if link.signIn.sender != nil {
		return pairing.ErrKey
	}

	track, err := webrtc.NewTrackLocalStaticSample(webrtc.RTPCodecCapability{
		MimeType: webrtc.MimeTypeVP9, ClockRate: signInVideoClock, SDPFmtpLine: signInProfile,
	}, signInTrackID, signInStreamID)
	if err != nil {
		return err
	}

	transceiver, err := link.conn.AddTransceiverFromTrack(track, webrtc.RTPTransceiverInit{Direction: webrtc.RTPTransceiverDirectionSendonly})
	if err != nil {
		return err
	}

	link.signIn.sender = track
	link.signIn.ack = make(chan struct{})
	link.conn.OnTrack(func(*webrtc.TrackRemote, *webrtc.RTPReceiver) { go link.Close() })
	go func() {
		for {
			if _, _, err := transceiver.Sender().ReadRTCP(); err != nil {
				return
			}
		}
	}()

	return nil
}

func (link *Link) receiveSignInVideo() {
	tracks := make(chan *webrtc.TrackRemote, 1)
	link.signIn.receiver = tracks
	var seen atomic.Bool
	link.conn.OnTrack(func(track *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		codec := track.Codec()
		if track.ID() != signInTrackID || track.StreamID() != signInStreamID ||
			codec.MimeType != webrtc.MimeTypeVP9 || codec.SDPFmtpLine != signInProfile || seen.Swap(true) {
			go link.Close()

			return
		}

		tracks <- track
	})
}

// SendPhysicalSignInFrame は照合済みの物理サインイン接続に、圧縮した画面を送る。
func (s *Stream) SendPhysicalSignInFrame(ctx context.Context, frame []byte, duration time.Duration) error {
	link := s.link

	const frameLimit = 1 << 24
	if link.Purpose() != authentication.PhysicalSignIn || link.signIn.sender == nil || len(frame) == 0 || len(frame) > frameLimit || duration <= 0 {
		return pairing.ErrKey
	}

	if err := link.Recheck(ctx); err != nil {
		link.Close()

		return err
	}

	select {
	case <-link.done:
		return ErrClosed
	default:
		return link.signIn.sender.WriteSample(media.Sample{Data: frame, Duration: duration})
	}
}

// PhysicalSignInTrack は照合済みの操作側で、サインイン用の画面トラックを待つ。
func (s *Stream) PhysicalSignInTrack(ctx context.Context) (*webrtc.TrackRemote, error) {
	link := s.link
	if link.Purpose() != authentication.PhysicalSignIn || link.signIn.receiver == nil {
		return nil, pairing.ErrKey
	}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-link.done:
		return nil, ErrClosed
	case track := <-link.signIn.receiver:
		if err := link.Recheck(ctx); err != nil {
			link.Close()

			return nil, err
		}

		select {
		case <-link.done:
			return nil, ErrClosed
		default:
			return track, nil
		}
	}
}
