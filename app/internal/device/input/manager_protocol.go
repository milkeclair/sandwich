package input

import "time"

type managerPoint struct{ X, Y *int32 }

type managerTarget struct {
	Window uint64
	PID    uint32
}

const (
	managerWheelStep         = 120
	administrativeArmTimeout = 30 * time.Second
)

const (
	beginAction     = "begin"
	keepaliveAction = "keepalive"
	textAction      = "text"
	clickAction     = "click"
	rightButton     = "right"
)

type managerValue struct {
	Point  *managerPoint
	Code   string
	Text   string
	Scroll int
}

type managerAction struct {
	Kind  string
	Share string
	managerValue
	Target *managerTarget `json:",omitempty"`
}
