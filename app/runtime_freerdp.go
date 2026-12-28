//go:build freerdp && cgo

package main

type runtimeState struct {
	runtimeStateCore
	handoffViewer *viewerHandoff
}
