package winconsole

import (
	"os"
	"strconv"
)

// PipeLaunch は起動元のプロセスと、起動元が用意したローカルパイプを渡す。
type PipeLaunch struct {
	PID     uint32
	Started uint64
	Path    string
}

func (launch PipeLaunch) Args() []string {
	return []string{
		strconv.FormatUint(uint64(launch.PID), 10),
		strconv.FormatUint(launch.Started, 10),
		launch.Path,
	}
}

func ParseConsoleLaunch(args []string) (PipeLaunch, error) {
	return parsePipeLaunch(args, pipePrefix)
}

func ParsePhysicalSignInLaunch(args []string) (PipeLaunch, error) {
	return parsePipeLaunch(args, signInPipePrefix)
}

func parsePipeLaunch(args []string, prefix string) (PipeLaunch, error) {
	if len(args) != 3 || !validPipePath(args[2], prefix) {
		return PipeLaunch{}, os.ErrInvalid
	}
	pid, err := strconv.ParseUint(args[0], 10, 32)
	if err != nil || pid == 0 {
		return PipeLaunch{}, os.ErrInvalid
	}
	started, err := strconv.ParseUint(args[1], 10, 64)
	if err != nil || started == 0 {
		return PipeLaunch{}, os.ErrInvalid
	}
	return PipeLaunch{PID: uint32(pid), Started: started, Path: args[2]}, nil
}
