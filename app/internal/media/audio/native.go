//go:build (darwin || windows) && cgo

package audio

/*
void *outputOpen(void);
int outputRead(void *, void *);
void outputClose(void *);
*/
import "C"

import (
	"context"
	"runtime"
	"time"
	"unsafe"
)

func capture(ctx context.Context, send func(Packet)) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	device := C.outputOpen()
	if device == nil {
		return
	}
	defer C.outputClose(device)
	const interval = 5 * time.Millisecond
	tick := time.NewTicker(interval)
	defer tick.Stop()
	var p Packet
	for ctx.Err() == nil {
		switch C.outputRead(device, unsafe.Pointer(&p[0])) {
		case 1:
			send(p)
		case 0:
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
		default:
			return
		}
	}
}
