package host

import "github.com/milkeclair/sandwich/app/internal/device/input"

func relativeEvent(event input.Event, cmd command) (input.Event, bool) {
	event.Relative = true

	switch cmd.Kind {
	case moveInput:
		const limit = 32767
		if cmd.X < -limit || cmd.X > limit || cmd.Y < -limit || cmd.Y > limit || (cmd.X == 0 && cmd.Y == 0) {
			return input.Event{}, false
		}

		event.X = cmd.X
	case buttonInput:
		event.Y = 0
	case wheelInput:
	default:
		return input.Event{}, false
	}

	return event, true
}
