package host

import "github.com/milkeclair/sandwich/app/internal/transport/signininput"

const (
	allowInput  = "allow"
	shownInput  = "shown"
	moveInput   = "move"
	buttonInput = "button"
)

type videoOptions struct {
	clipInfo
	Enabled               bool
	FPS, Limit, PreviewID int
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

type command struct {
	videoOptions
	coordinates
	keyState
	consentCommand
	Kind    string
	Expired bool
}
