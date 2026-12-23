package session

import "testing"

func requested(t *testing.T) *Exchange {
	t.Helper()

	host := listening(t)
	if !host.Receive([]byte(`{"type":"request"}`)) {
		t.Fatal("接続要求を受け付けない")
	}

	return host
}

func TestEarlyOffer(t *testing.T) {
	if requested(t).Send(`{"type":"offer"}`) {
		t.Fatal("一時鍵の交換前にホストが映像交渉を開始した")
	}
}

func TestEarlyViewer(t *testing.T) {
	if introducedViewer(t).Receive([]byte(`{"type":"offer"}`)) {
		t.Fatal("操作側が照合前の映像交渉を受け付けた")
	}
}

type peers struct{ host, viewer *Exchange }

func disclose(t *testing.T, pair peers) {
	t.Helper()
	host, viewer := pair.host, pair.viewer

	if !host.Send(`{"type":"hostKey"}`) || !viewer.Receive([]byte(`{"type":"hostKey"}`)) {
		t.Fatal("ホストの一時公開鍵を交換できない")
	}

	if !viewer.Send(`{"type":"viewerKey"}`) || !host.Receive([]byte(`{"type":"viewerKey"}`)) {
		t.Fatal("操作側の一時公開鍵を交換できない")
	}
}

func TestEarlyReveal(t *testing.T) {
	if introducedViewer(t).Send(`{"type":"viewerKey"}`) {
		t.Fatal("ホストの鍵が届く前に開示した")
	}
}

func TestRepeatedKey(t *testing.T) {
	viewer := introducedViewer(t)
	if !viewer.Receive([]byte(`{"type":"hostKey"}`)) {
		t.Fatal("最初の鍵を受理できない")
	}

	if viewer.Receive([]byte(`{"type":"hostKey"}`)) {
		t.Fatal("同じ要求で鍵を再度受け付けた")
	}
}

func TestRejectAfterKeys(t *testing.T) {
	host := requested(t)
	exchangeKeys(t, peers{host: host, viewer: introducedViewer(t)})

	if !host.Send(`{"type":"reject"}`) {
		t.Fatal("交換後に拒否できない")
	}
}

func TestCanceledExchange(t *testing.T) {
	host := requested(t)
	if !host.Send(`{"type":"hostKey"}`) {
		t.Fatal("ホストの一時公開鍵を送信できない")
	}

	if host.Retry() != 0 {
		t.Fatal("鍵交換の途中から受付を再開した")
	}
}

func exchangeKeys(t *testing.T, pair peers) {
	t.Helper()
	host, viewer := pair.host, pair.viewer
	disclose(t, pair)

	if !viewer.Send(`{"type":"checked"}`) || !host.Receive([]byte(`{"type":"checked"}`)) {
		t.Fatal("操作側の確認が届かない")
	}
}

func TestBeforeCheck(t *testing.T) {
	host := requested(t)
	disclose(t, peers{host: host, viewer: introducedViewer(t)})

	if host.Send(`{"type":"offer"}`) {
		t.Fatal("操作側の確認前に接続を開始した")
	}
}
