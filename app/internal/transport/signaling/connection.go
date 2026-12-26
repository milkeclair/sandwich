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

type invitation struct {
	notify      func(string, string)
	nonce       string
	expected    *pairing.Device
	desktopOnly bool
	name        string
	request     requestPhase
}

type reception struct {
	permissions bool
	receiver    *Receiver
	startup     *startup
	host        bool
	verify      bool
}

type viewLease struct {
	lease   *time.Timer
	endView context.CancelFunc
	expired bool
}

type channel struct {
	id         string
	cancel     context.CancelFunc
	out        chan string
	online     chan struct{}
	retryAfter time.Duration
}

type connection struct {
	invitation
	reception
	viewLease
	channel
}
type (
	destination struct {
		Name, Local string
		Expected    *pairing.Device
	}
	command struct {
		ID, Action, Path, Data string
		destination
	}
	event struct{ ID, Kind, Data string }
)
