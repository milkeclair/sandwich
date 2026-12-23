//go:build linux && !android

package audio

import (
	"context"
	"io"
	"os/exec"
)

func capture(ctx context.Context, send func(Packet)) {
	// 入力の既定値はマイクになり得るので、出力モニターを明示する。
	cmd := exec.CommandContext(ctx, "parec", "--device=@DEFAULT_MONITOR@", "--raw", "--format=s16le", "--rate=48000", "--channels=1", "--latency-msec=20")

	pipe, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return
	}

	defer func() { _ = cmd.Wait() }()

	var packet Packet
	for ctx.Err() == nil {
		if _, err := io.ReadFull(pipe, packet[:]); err != nil {
			return
		}

		send(packet)
	}
}
