//go:build !freerdp || !cgo || android

package main

func (*runtimeState) bindDesktop() {}
