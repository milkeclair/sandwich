// Package audio は端末の再生音を48kHz、モノラル、符号付き16bitのPCMで取得する。
package audio

import "context"

// Size は10ms分のバイト数。SCTPで分割せずに送れる長さにする。
const Size = 960

// Packet の各サンプルはリトルエンディアンで並ぶ。
type Packet [Size]byte

// Stream は取り込みが終了するか、ctx がキャンセルされるまで呼び出し元を待たせる。
func Stream(ctx context.Context, send func(Packet)) {
	capture(ctx, send)
}
