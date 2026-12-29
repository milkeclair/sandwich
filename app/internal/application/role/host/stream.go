package host

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

type sharing struct {
	local  string
	cancel context.CancelFunc
	notify func(string, string)
	answer <-chan string
}
type ending struct{ kind, reason string }

func (s *Session) connect(ctx context.Context, call sharing, screen display) ending {
	failed := ending{kind: eventEnd, reason: "接続を終了しました。"}

	restore := new(repairs)

	conn, estimate, err := peer.NewSender(restore)
	if err != nil {
		return failed
	}

	defer func() { _ = conn.Close() }()

	video, err := attach(conn, len(screen.screens))
	if err != nil {
		return failed
	}

	video.repairs, video.rate.estimate = restore, estimate
	if screen.desk.video != nil {
		video.source = screen.desk.video
	}

	defer func() { video.reset() }()

	sound, channel, err := channels(conn)
	if err != nil {
		return failed
	}

	tracks := mediaTracks{channel: channel, sound: sound, video: video}

	return s.stream(ctx, call, broadcast{mediaTracks: tracks, display: screen, conn: conn})
}
