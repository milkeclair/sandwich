//go:build freerdp && cgo

package rdp

// #include <stdint.h>
import "C"

import (
	"runtime/cgo"
	"unsafe"
)

//export streamRead
func streamRead(handle C.uintptr_t, data unsafe.Pointer, size C.int) C.int {
	if size <= 0 || data == nil {
		return 0
	}
	link := cgo.Handle(handle).Value().(*stream)
	return C.int(link.read(unsafe.Slice((*byte)(data), int(size))))
}

//export streamWrite
func streamWrite(handle C.uintptr_t, data unsafe.Pointer, size C.int) C.int {
	if size <= 0 || data == nil {
		return -1
	}
	link := cgo.Handle(handle).Value().(*stream)
	n, err := link.conn.Write(unsafe.Slice((*byte)(data), int(size)))
	if err != nil || n != int(size) {
		link.stop()
		return -1
	}
	return size
}

//export streamStop
func streamStop(handle C.uintptr_t) {
	cgo.Handle(handle).Value().(*stream).stop()
}
