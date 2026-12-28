//go:build windows && amd64

package winconsole

import (
	"os"
	"strconv"
)

const PhysicalConsentFlag = "--consent"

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

func ParseLoginLaunch(args []string) (PipeLaunch, error) {
	return parsePipeLaunch(args, loginPipePrefix)
}

// ConsentLaunch binds a distinct capture worker to the approved physical logon.
type ConsentLaunch struct {
	Logon PhysicalLogon
	Pipe  PipeLaunch
}

func (launch ConsentLaunch) Args() []string {
	return append([]string{
		strconv.FormatUint(uint64(launch.Logon.Session), 10),
		strconv.FormatUint(launch.Logon.Started, 10),
	}, launch.Pipe.Args()...)
}

func ParseConsentLaunch(args []string) (ConsentLaunch, error) {
	const consentArgumentCount = 5
	if len(args) != consentArgumentCount {
		return ConsentLaunch{}, os.ErrInvalid
	}

	session, err := strconv.ParseUint(args[0], 10, 32)
	if err != nil || !attachedConsole(uint32(session)) {
		return ConsentLaunch{}, os.ErrInvalid
	}

	started, err := strconv.ParseUint(args[1], 10, 63)
	if err != nil || started == 0 {
		return ConsentLaunch{}, os.ErrInvalid
	}

	pipe, err := parsePipeLaunch(args[2:], consentPipePrefix)
	if err != nil {
		return ConsentLaunch{}, err
	}

	return ConsentLaunch{Logon: PhysicalLogon{Session: uint32(session), Started: started}, Pipe: pipe}, nil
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
