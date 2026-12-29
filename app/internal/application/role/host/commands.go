package host

import "github.com/milkeclair/sandwich/app/internal/device/signininput"

const (
	allowInput  = "allow"
	shownInput  = "shown"
	moveInput   = "move"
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
	Motion uint32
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
