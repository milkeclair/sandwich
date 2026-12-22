//go:build !freerdp || !cgo

package main

func (*runtimeState) bindDesktop() {}
