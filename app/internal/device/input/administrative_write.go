package input

import (
	"encoding/json"
	"time"
)

func (relay administrativeRelay) write(action managerAction) bool {
	const writeTimeout = 100 * time.Millisecond

	raw, err := json.Marshal(action)
	if err != nil || relay.channel.SetDeadline(time.Now().Add(writeTimeout)) != nil {
		return false
	}

	frame := append(raw, '\n')
	count, err := relay.channel.Write(frame)

	return err == nil && count == len(frame)
}
