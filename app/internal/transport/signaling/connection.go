package signaling

import (
	"context"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

type requestPhase uint8

const (
	noRequest requestPhase = iota
	checkingRequest
	deliveredRequest
)

type connection struct {
	notify      func(string, string)
	nonce       string
	expected    *pairing.Device
	desktopOnly bool
	receiver    *Receiver
	startup     *startup
	lease       *time.Timer
	endView     context.CancelFunc
	expired     bool
	name        string
	host        bool
	request     requestPhase
	verify      bool
	id          string
	cancel      context.CancelFunc
	out         chan string
	online      chan struct{}
	retryAfter  time.Duration
}
type (
	command struct {
		ID, Action, Path, Data, Name, Local string
		Expected                            *pairing.Device
		DesktopOnly                         bool
	}
	event struct{ ID, Kind, Data string }
)
