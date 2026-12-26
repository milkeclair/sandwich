package signaling

import "testing"

func permissionClient() *Client {
	client := New("https://example.org/")
	client.active = &connection{host: true, nonce: "current", notify: func(string, string) {}, permissions: true, out: make(chan string, 2)}

	return client
}

func TestPermissionOnce(t *testing.T) {
	client := permissionClient()
	client.Begin("current")
	client.Begin("current")

	if len(client.active.out) != 1 || <-client.active.out != `{"type":"permissions"}` {
		t.Fatal("OSの確認開始を一度だけ通知できない")
	}
}

func TestPermissionStale(t *testing.T) {
	client := permissionClient()
	client.Begin("previous")

	if len(client.active.out) != 0 {
		t.Fatal("古い承認で許可待ちになった")
	}
}

func TestPermissionChecked(t *testing.T) {
	client := permissionClient()
	payload, reason := client.decision(t.Context(), transport{link: client.active}, Decision{Type: checkedType, Ready: true})

	if reason != "" || payload == "" || len(client.active.out) != 1 {
		t.Fatal("操作側の照合完了をアプリと仲介先に通知できない")
	}
}
