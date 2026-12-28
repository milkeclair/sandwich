//go:build windows && amd64

package winconsole

import "testing"

func TestServicePID(t *testing.T) {
	if !matchesRegisteredService(pipePeer{pid: 42, session: 0}, 42) {
		t.Fatal("セッション0で動作中の登録済みサービスを拒否した")
	}

	if matchesRegisteredService(pipePeer{pid: 42, session: 0}, 43) || matchesRegisteredService(pipePeer{pid: 42, session: 3}, 42) || matchesRegisteredService(pipePeer{pid: 0, session: 0}, 0) {
		t.Fatal("異なるパイプサーバーを登録済みサービスとして扱った")
	}
}

func TestPipeRoles(t *testing.T) {
	service := pipePeer{pid: 8, session: 0, logon: "S-1-5-18"}

	worker := pipePeer{pid: 9, session: 3, logon: "S-1-5-18"}
	if !service.matchesService(service, 3) || !worker.matches(worker, 3) {
		t.Fatal("監督サービスと物理コンソールの取得プロセスを照合できない")
	}

	if worker.matchesService(worker, 3) || service.matches(service, 3) ||
		service.matchesService(worker, 3) || worker.matches(worker, 4) ||
		service.matchesService(service, 0xffffffff) {
		t.Fatal("役割違いか、物理コンソールが変わった接続を許可した")
	}
}

func TestMatchingPipePeer(t *testing.T) {
	granted := pipePeer{pid: 42, session: 3, logon: "test-logon"}
	if !granted.matches(granted, 3) {
		t.Fatal("起動した現地の相手プロセスを拒否した")
	}
}

func TestForeignPeer(t *testing.T) {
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

func TestConsoleChange(t *testing.T) {
	granted := pipePeer{pid: 42, session: 3, logon: "test-logon"}
	if granted.matches(granted, 4) || granted.matches(granted, 0xffffffff) {
		t.Fatal("コンソール切替後も古い相手プロセスを許可した")
	}
}
