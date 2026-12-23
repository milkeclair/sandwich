//go:build freerdp && cgo

package rdp

// #include <stdint.h>
import "C"

import (
	"math"
	"runtime/cgo"
	"unsafe"
)

func streamFor(handle cgo.Handle) *stream {
	link, ok := handle.Value().(*stream)
	if !ok {
		return nil
	}

	return link
}

//export streamRead
func streamRead(handle C.uintptr_t, data unsafe.Pointer, size C.int) C.int {
	if size <= 0 || data == nil {
		return 0
	}

	link := streamFor(cgo.Handle(handle))
	if link == nil {
		return 0
	}

	count := link.read(unsafe.Slice((*byte)(data), int(size)))
	if count < -1 || count > math.MaxInt32 {
		link.stop()
		return 0
	}
	return C.int(count)
}

//export streamWrite
func streamWrite(handle C.uintptr_t, data unsafe.Pointer, size C.int) C.int {
	if size <= 0 || data == nil {
		return -1
	}

	link := streamFor(cgo.Handle(handle))
	if link == nil {
		return -1
	}

	n, err := link.conn.Write(unsafe.Slice((*byte)(data), int(size)))
	if err != nil || n != int(size) {
		link.stop()
		return -1
	}
	return size
}

//export streamStop
func streamStop(handle C.uintptr_t) {
	if link := streamFor(cgo.Handle(handle)); link != nil {
		link.stop()
	}
}
