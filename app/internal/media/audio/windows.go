//go:build windows && cgo

package audio

/*
#cgo LDFLAGS: -lole32 -luuid
*/
import "C"
