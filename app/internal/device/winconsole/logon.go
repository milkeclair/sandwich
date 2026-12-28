package winconsole

import (
	"encoding/binary"
	"math"
)

// PhysicalLogon identifies one logged-on, unlocked physical console session.
type PhysicalLogon struct {
	Session uint32
	Started uint64
}

func (logon PhysicalLogon) Matches(current PhysicalLogon, known bool) bool {
	return known && attachedConsole(logon.Session) && logon.Started != 0 && logon == current
}

func unlockedLogon(data []byte, active uint32) (PhysicalLogon, bool) {
	// WTSINFOEXW level 1 on Windows x64. The SDK aligns the Data union and
	// the first LARGE_INTEGER, LogonTime, to eight-byte boundaries.
	const dataOffset = 8

	const logonTimeOffset = dataOffset + 160
	if len(data) < logonTimeOffset+8 || binary.LittleEndian.Uint32(data[:4]) != 1 {
		return PhysicalLogon{}, false
	}

	session := binary.LittleEndian.Uint32(data[dataOffset:])
	state := binary.LittleEndian.Uint32(data[dataOffset+4:])
	flags := binary.LittleEndian.Uint32(data[dataOffset+8:])
	started := binary.LittleEndian.Uint64(data[logonTimeOffset:])
	const activeState = 0 // WTSActive

	const unlocked = 1 // WTS_SESSIONSTATE_UNLOCK on supported Windows versions
	if !sameConsole(session, active) || state != activeState || flags != unlocked || started == 0 || started > math.MaxInt64 {
		return PhysicalLogon{}, false
	}

	return PhysicalLogon{Session: session, Started: started}, true
}
