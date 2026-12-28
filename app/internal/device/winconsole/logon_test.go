//go:build windows && amd64

package winconsole

import (
	"encoding/binary"
	"testing"
)

func TestReusedSession(t *testing.T) {
	granted := PhysicalLogon{Session: 3, Started: 100}

	const known, unknown = true, false
	if !granted.Matches(PhysicalLogon{Session: 3, Started: 100}, known) {
		t.Fatal("the approved logon was not recognised")
	}

	if granted.Matches(PhysicalLogon{Session: 3, Started: 200}, known) ||
		granted.Matches(PhysicalLogon{Session: 4, Started: 100}, known) || granted.Matches(granted, unknown) {
		t.Fatal("approval continued after the physical logon changed")
	}
}

func TestUnlockedSession(t *testing.T) {
	const session = 7
	const started = 123456
	record := activeLogonFixture(session, started)

	if logon, ok := unlockedLogon(record[:], session); !ok || logon != (PhysicalLogon{Session: session, Started: started}) {
		t.Fatal("active unlocked console was not identified")
	}

	if _, ok := unlockedLogon(record[:], session+1); ok {
		t.Fatal("a different session was accepted")
	}

	if _, ok := unlockedLogon(record[:175], session); ok {
		t.Fatal("a truncated logon time was accepted")
	}

	for _, flag := range []uint32{0, 2, 0xffffffff} {
		binary.LittleEndian.PutUint32(record[16:20], flag)

		if _, ok := unlockedLogon(record[:], session); ok {
			t.Fatalf("locked or unknown session flag accepted: %d", flag)
		}
	}

	binary.LittleEndian.PutUint32(record[16:20], 1)
	binary.LittleEndian.PutUint32(record[12:16], 4) // WTSDisconnected

	if _, ok := unlockedLogon(record[:], session); ok {
		t.Fatal("disconnected session was accepted")
	}
}

func activeLogonFixture(session uint32, started uint64) [176]byte {
	var record [176]byte
	binary.LittleEndian.PutUint32(record[:4], 1)
	binary.LittleEndian.PutUint32(record[8:12], session)
	binary.LittleEndian.PutUint32(record[16:20], 1)
	binary.LittleEndian.PutUint64(record[168:176], started)

	return record
}
