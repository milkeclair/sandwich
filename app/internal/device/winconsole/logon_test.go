package winconsole

import (
	"encoding/binary"
	"testing"
)

func TestPhysicalLogonGrantDoesNotSurviveSessionReuse(t *testing.T) {
	granted := PhysicalLogon{Session: 3, Started: 100}
	if !granted.Matches(PhysicalLogon{Session: 3, Started: 100}, true) {
		t.Fatal("the approved logon was not recognised")
	}

	if granted.Matches(PhysicalLogon{Session: 3, Started: 200}, true) ||
		granted.Matches(PhysicalLogon{Session: 4, Started: 100}, true) || granted.Matches(granted, false) {
		t.Fatal("approval continued after the physical logon changed")
	}
}

func TestUnlockedLogonRequiresActiveMatchingSession(t *testing.T) {
	const session = 7
	const started = 123456
	data := activeLogonFixture(session, started)

	if logon, ok := unlockedLogon(data[:], session); !ok || logon != (PhysicalLogon{Session: session, Started: started}) {
		t.Fatal("active unlocked console was not identified")
	}

	if _, ok := unlockedLogon(data[:], session+1); ok {
		t.Fatal("a different session was accepted")
	}

	if _, ok := unlockedLogon(data[:175], session); ok {
		t.Fatal("a truncated logon time was accepted")
	}

	for _, flag := range []uint32{0, 2, 0xffffffff} {
		binary.LittleEndian.PutUint32(data[16:20], flag)

		if _, ok := unlockedLogon(data[:], session); ok {
			t.Fatalf("locked or unknown session flag accepted: %d", flag)
		}
	}

	binary.LittleEndian.PutUint32(data[16:20], 1)
	binary.LittleEndian.PutUint32(data[12:16], 4) // WTSDisconnected

	if _, ok := unlockedLogon(data[:], session); ok {
		t.Fatal("disconnected session was accepted")
	}
}

func activeLogonFixture(session uint32, started uint64) [176]byte {
	var data [176]byte
	binary.LittleEndian.PutUint32(data[:4], 1)
	binary.LittleEndian.PutUint32(data[8:12], session)
	binary.LittleEndian.PutUint32(data[16:20], 1)
	binary.LittleEndian.PutUint64(data[168:176], started)

	return data
}
