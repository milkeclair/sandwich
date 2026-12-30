package host

import "github.com/milkeclair/sandwich/app/internal/device/signininput"

const (
	aliveInput  = "alive"
	allowInput  = "allow"
	shownInput  = "shown"
	moveInput   = "move"
	wheelInput  = "wheel"
	buttonInput = "button"
)

type videoOptions struct {
	clipInfo
	Enabled, CursorSync, Fixed bool
	FPS, Limit, PreviewID      int
}

type coordinates struct {
	Screen, Generation, X, Y int
}

type keyState struct {
	Code string
	Down bool
}

type clipInfo struct {
	Sync  bool
	Value string
}

type consentCommand struct {
	ConsentID     string
	ConsentFrame  uint32
	ConsentAction signininput.Action
}

type controlInput struct {
	Relative bool
	Motion   uint32
	coordinates
	keyState
	consentCommand
}

type command struct {
	videoOptions
	controlInput
	Kind    string
	Expired bool
}
