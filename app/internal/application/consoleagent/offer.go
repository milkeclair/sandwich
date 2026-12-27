package consoleagent

import (
	"os"
	"strconv"

	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
)

type launchOffer struct {
	pid     uint32
	started uint64
	pipe    string
}

func (offer launchOffer) args() []string {
	return []string{
		strconv.FormatUint(uint64(offer.pid), 10),
		strconv.FormatUint(offer.started, 10),
		offer.pipe,
	}
}

func parseOffer(args []string) (launchOffer, error) {
	if len(args) != 3 || !winconsole.IsLocalConsolePipePath(args[2]) {
		return launchOffer{}, os.ErrInvalid
	}

	pid, err := strconv.ParseUint(args[0], 10, 32)
	if err != nil || pid == 0 {
		return launchOffer{}, os.ErrInvalid
	}

	started, err := strconv.ParseUint(args[1], 10, 64)
	if err != nil || started == 0 {
		return launchOffer{}, os.ErrInvalid
	}

	return launchOffer{pid: uint32(pid), started: started, pipe: args[2]}, nil
}
