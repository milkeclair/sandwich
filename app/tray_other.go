//go:build !linux || android

package main

func trayAvailable() bool { return true }
