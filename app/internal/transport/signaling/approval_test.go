package signaling

import "testing"

func TestRecoveryWithdrawn(t *testing.T) {
	client, _ := recoveryHost(t)
	if reason := client.unavailable(checkedType, availability{}); reason != reasonApproval {
		t.Fatal("撤回した復旧許可の終了理由", reason)
	}
}

func TestDesktopPending(t *testing.T) {
	client := Client{}
	if reason := client.unavailable(checkedType, availability{}); reason != "" {
		t.Fatal("通常画面での承認待ちを打ち切りました", reason)
	}
}
