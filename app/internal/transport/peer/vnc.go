package peer

import (
	"context"
	"errors"
	"net"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

// OpenVNC はVNC用に照合されたチャネルだけをTLSに渡す。
func (link *Link) OpenVNC(ctx context.Context) (VNCConn, error) {
	stream, err := link.Open(ctx, authentication.VNC)
	if err != nil {
		return nil, err
	}

	return &vncConn{Stream: stream}, nil
}

// VNCConn はTLSで扱える復旧用の通信路。
type VNCConn interface {
	net.Conn
	SendName(context.Context, string) error
	ReadName(context.Context) (string, error)
	// CloseWrite はWayVNCの最終応答を届けてから送信を終える。
	CloseWrite() error
}

type vncConn struct {
	*Stream
	read  sync.Mutex
	write sync.Mutex
}

// net.Connは複数の呼び出しを許すが、Streamの読み残しは同時に扱えない。
func (c *vncConn) Read(buf []byte) (int, error) {
	c.read.Lock()
	defer c.read.Unlock()

	return c.Stream.Read(buf)
}

func (c *vncConn) Write(buf []byte) (int, error) {
	c.write.Lock()
	defer c.write.Unlock()

	return c.Stream.Write(buf)
}

func (c *vncConn) SetReadDeadline(deadline time.Time) error {
	return c.channel.SetReadDeadline(deadline)
}

func (c *vncConn) SetWriteDeadline(deadline time.Time) error {
	return c.channel.SetWriteDeadline(deadline)
}

func (c *vncConn) SetDeadline(deadline time.Time) error {
	return errors.Join(c.SetReadDeadline(deadline), c.SetWriteDeadline(deadline))
}

// TLSの診断情報に端末IDやICEのアドレスを含めない。
type channelAddr string

func (channelAddr) Network() string { return "webrtc" }

func (addr channelAddr) String() string { return string(addr) }

func (c *vncConn) LocalAddr() net.Addr { return channelAddr("local") }

func (c *vncConn) RemoteAddr() net.Addr { return channelAddr("remote") }

// 直後に接続全体を閉じると、認証拒否の応答より先にSCTPが切断される。
func (c *vncConn) CloseWrite() error {
	c.write.Lock()
	defer c.write.Unlock()

	return c.channel.Close()
}

// SendName はWayVNCから届く先頭のデータを送る前に一度呼ぶ。
func (c *vncConn) SendName(ctx context.Context, name string) error {
	c.write.Lock()
	defer c.write.Unlock()

	return c.sendName(ctx, name)
}

// ReadName は証明書の照合名だけを受け取り、RFBの開始行を残す。
func (c *vncConn) ReadName(ctx context.Context) (string, error) {
	c.read.Lock()
	defer c.read.Unlock()

	return c.receiveName(ctx)
}

// VNCTarget はOpenVNCの処理を終えた操作側で今回の登録先を取り出す。
func (link *Link) VNCTarget(local string) (pairing.Device, bool) {
	if !link.accepted || !link.taken || link.Purpose() != authentication.VNC || local != link.recovery.Local {
		return pairing.Device{}, false
	}

	return link.recovery.Target, true
}

// RDPTarget は認証済みの RDP 接続と同じ登録端末を引き継ぎ先として返す。
func (link *Link) RDPTarget(local string) (pairing.Device, bool) {
	if !link.accepted || !link.taken || link.Purpose() != authentication.RDP || local != link.recovery.Local {
		return pairing.Device{}, false
	}

	return link.recovery.Target, true
}
