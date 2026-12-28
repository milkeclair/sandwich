//go:build windows && amd64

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

func unlockedLogon(record []byte, active uint32) (PhysicalLogon, bool) {
	// WTSINFOEXW level 1 on Windows x64. The SDK aligns the Data union and
	// the first LARGE_INTEGER, LogonTime, to eight-byte boundaries.
	const dataOffset = 8

	const logonTimeOffset = dataOffset + 160
	if len(record) < logonTimeOffset+8 || binary.LittleEndian.Uint32(record[:4]) != 1 {
		return PhysicalLogon{}, false
	}

	session := binary.LittleEndian.Uint32(record[dataOffset:])
	status := binary.LittleEndian.Uint32(record[dataOffset+4:])
	flags := binary.LittleEndian.Uint32(record[dataOffset+8:])
	started := binary.LittleEndian.Uint64(record[logonTimeOffset:])
	const activeState = 0 // WTSActive

	const unlocked = 1 // WTS_SESSIONSTATE_UNLOCK on supported Windows versions
	if !sameConsole(session, active) || status != activeState || flags != unlocked || started == 0 || started > math.MaxInt64 {
		return PhysicalLogon{}, false
	}

	return PhysicalLogon{Session: session, Started: started}, true
}
