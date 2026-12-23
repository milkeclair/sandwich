//go:build freerdp && cgo

package rdp

// #include "stream.h"
import "C"

import (
	"context"
	"io"
	"runtime/cgo"
	"sync"
)

// Connect は照合済みの接続を引き取り、終了まで同じ経路を使う。
// 通信側のCloseは待機中のReadとWriteも終了させる必要がある。
// 呼び出し元は接続成功後も含め、処理終了時にCloseを呼ぶ。
func (client *Client) Connect(ctx context.Context, conn io.ReadWriteCloser) error {
	if conn == nil {
		return ErrStream
	}
	if client.instance == nil || client.stream != nil || ctx.Err() != nil {
		_ = conn.Close()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return ErrStream
	}
	if err := client.bind(ctx, conn); err != nil {
		return err
	}

	return client.negotiate(ctx)
}

func (client *Client) bind(ctx context.Context, conn io.ReadWriteCloser) error {
	link := newStream(ctx, conn)
	link.login.prompt, link.login.roots = client.Prompt, client.roots
	client.Prompt = nil
	handle := cgo.NewHandle(link)
	native := C.bind_stream(client.instance.context, C.uintptr_t(handle))
	if native == nil {
		handle.Delete()
		link.stop()
		return ErrInit
	}
	client.stream = link
	link.native = native
	link.cancel = context.AfterFunc(ctx, link.stop)
	go link.receive()
	return nil
}

func (client *Client) negotiate(ctx context.Context) error {
	link := client.stream
	if C.freerdp_connect(client.instance) == 0 {
		client.Close()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if link.login.err != nil {
			return link.login.err
		}
		return ErrStream
	}
	client.connected = true
	if !link.login.verified || !link.login.submitted || link.login.err != nil {
		client.Close()
		return ErrLogin
	}
	if ctx.Err() != nil {
		client.Close()
		return ctx.Err()
	}
	return nil
}

func (link *stream) release() {
	link.cancel()
	link.login.prompt = nil
	link.stop()
	<-link.done
	cgo.Handle(link.native.handle).Delete()
	C.release_stream(link.native)
}

type stream struct {
	login   login
	conn    io.ReadWriteCloser
	native  *C.Stream
	mu      sync.Mutex
	pending []byte
	closed  bool
	drained chan struct{}
	stopped chan struct{}
	done    chan struct{}
	cancel  func() bool
	once    sync.Once
}

func newStream(ctx context.Context, conn io.ReadWriteCloser) *stream {
	prompt, cancel := context.WithCancel(ctx)
	return &stream{login: login{ctx: prompt, cancel: cancel}, conn: conn, drained: make(chan struct{}, 1), stopped: make(chan struct{}), done: make(chan struct{})}
}

func (link *stream) stop() {
	link.once.Do(func() {
		close(link.stopped)
		link.login.cancel()
		_ = link.conn.Close()
		link.mu.Lock()
		defer link.mu.Unlock()
		link.closed = true
		link.pending = nil
		if link.native != nil {
			C.SetEvent(link.native.ready)
		}
	})
}

// FreeRDPが読み切るまで同じバッファを保持し、先読みでメモリを増やさない。
func (link *stream) receive() {
	defer close(link.done)
	defer link.stop()
	const capacity = 16 << 10
	buf := make([]byte, capacity)
	for {
		count, err := link.conn.Read(buf)
		if count > 0 {
			link.mu.Lock()
			if link.closed {
				link.mu.Unlock()
				return
			}
			link.pending = buf[:count]
			C.SetEvent(link.native.ready)
			link.mu.Unlock()
			select {
			case <-link.stopped:
				return
			case <-link.drained:
			}
		}
		if err != nil || count == 0 {
			return
		}
	}
}

func (link *stream) read(buf []byte) int {
	link.mu.Lock()
	defer link.mu.Unlock()
	if link.closed {
		return 0
	}
	if len(link.pending) == 0 {
		return -1
	}
	count := copy(buf, link.pending)
	link.pending = link.pending[count:]
	if len(link.pending) == 0 {
		C.ResetEvent(link.native.ready)
		link.drained <- struct{}{}
	}
	return count
}
