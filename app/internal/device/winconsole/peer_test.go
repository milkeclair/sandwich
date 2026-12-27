package winconsole

import "testing"

func TestMatchingPipePeer(t *testing.T) {
	granted := pipePeer{pid: 42, session: 3, logon: "test-logon"}
	if !granted.matches(granted, 3) {
		t.Fatal("起動した現地の相手プロセスを拒否した")
	}
}

func TestRejectOtherPipePeer(t *testing.T) {
	granted := pipePeer{pid: 42, session: 3, logon: "test-logon"}
	for _, other := range []pipePeer{
		{pid: 43, session: 3, logon: "test-logon"},
		{pid: 42, session: 4, logon: "test-logon"},
		{pid: 42, session: 3, logon: "other-logon"},
		{pid: 42, session: 3},
	} {
		if granted.matches(other, 3) {
			t.Fatalf("承認していない相手プロセスを許可した: %+v", other)
		}
	}
}

func TestRejectPipeWhenConsoleChanges(t *testing.T) {
	granted := pipePeer{pid: 42, session: 3, logon: "test-logon"}
	if granted.matches(granted, 4) || granted.matches(granted, 0xffffffff) {
		t.Fatal("コンソール切替後も古い相手プロセスを許可した")
	}
}
