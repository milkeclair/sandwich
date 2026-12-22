package signaling

import (
	"context"
	"time"
)

type connection struct {
	receiver *Receiver
	startup  *startup
	lease    *time.Timer
	name     string
	host     bool
	verify   bool
	id       string
	cancel   context.CancelFunc
	out      chan string
	online   chan struct{}
}
type (
	command struct{ ID, Action, Path, Data, Name string }
	event   struct{ ID, Kind, Data string }
)
