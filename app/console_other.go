//go:build !windows

package main

import "context"

func prepareConsole(_ string) func(context.Context) error { return nil }
