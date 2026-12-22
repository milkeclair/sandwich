//go:build freerdp && cgo

package viewer

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/rdp"
)

// Command は実際に表示した画面の世代を操作に添える。
type Command struct {
	Generation uint64
	Event      input.Event
}

// Desktop は復旧用の接続一回に対応する。ウィンドウを閉じるときはRunのcontextを取り消す。
type Desktop struct {
	frames chan *rdp.Screen
}

// NewDesktop は表示待ちの画像を最新の一枚だけ保持する。
func NewDesktop() *Desktop {
	return &Desktop{frames: make(chan *rdp.Screen, 1)}
}

// Frames は接続が終了すると閉じる。
func (desk *Desktop) Frames() <-chan *rdp.Screen { return desk.frames }

// Run は照合済みの通信を引き取り、認証から終了まで同じgoroutineでFreeRDPを扱う。
func (desk *Desktop) Run(ctx context.Context, link *peer.Link, host string, prompt rdp.Prompt, commands <-chan Command) error {
	defer desk.finish()
	defer link.Close()
	client, err := rdp.New(host)
	if err != nil {
		return err
	}
	defer client.Close()
	client.Prompt = prompt
	stream, err := link.Open(ctx, authentication.RDP)
	if err != nil {
		return err
	}
	if err = client.Connect(ctx, stream); err != nil {
		return err
	}
	return desk.run(ctx, client, commands)
}

type desktopClient interface {
	Poll(context.Context) error
	Frame() *rdp.Screen
	Input(uint64, input.Event) error
}

func (desk *Desktop) run(ctx context.Context, client desktopClient, commands <-chan Command) error {
	for {
		if err := client.Poll(ctx); err != nil {
			return err
		}
		if err := drain(ctx, client, commands); err != nil {
			return err
		}
		if frame := client.Frame(); frame != nil {
			desk.discard()
			desk.frames <- frame
		}
	}
}

func (desk *Desktop) discard() {
	select {
	case <-desk.frames:
	default:
	}
}

func (desk *Desktop) finish() {
	desk.discard()
	close(desk.frames)
}

func drain(ctx context.Context, client desktopClient, commands <-chan Command) error {
	// マウスが動き続けても次の描画の処理に戻る。
	const batch = 32
	for range batch {
		if err := ctx.Err(); err != nil {
			return err
		}
		select {
		case command, ok := <-commands:
			if !ok {
				return context.Canceled
			}
			if err := client.Input(command.Generation, command.Event); err != nil {
				return err
			}
		default:
			return nil
		}
	}
	return nil
}
