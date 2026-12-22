package host

import "testing"

func TestPendingCancellation(t *testing.T) {
	host := waitingAnswer(t)
	host.CancelPending(testID)

	if host.Answer(testID, "late") {
		t.Fatal("取り消し後の応答を受け付けた")
	}
}

func TestOtherCancellation(t *testing.T) {
	host := waitingAnswer(t)
	host.CancelPending("other")

	if !host.Answer(testID, "current") {
		t.Fatal("以前の取り消しで新しい接続を停止した")
	}
}

func TestEstablishedCancellation(t *testing.T) {
	host := waitingAnswer(t)
	if !host.Answer(testID, "current") {
		t.Fatal("応答を受理できない")
	}

	host.CancelPending(testID)

	if host.halt != "" {
		t.Fatal("登録の確認期限内に仲介通信だけの切断で共有が停止した")
	}
}
