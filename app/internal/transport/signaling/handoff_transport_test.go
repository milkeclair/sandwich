package signaling

import (
	"net/http"
	"testing"
)

func TestHandoffPath(t *testing.T) {
	client := WithHandoff("https://example.org/", nil)

	if got := client.socketPath(resumePath); got != "/v2/resume?handoff=1" {
		t.Fatal(got)
	}

	if got := client.socketPath("/v2/viewer/ABCD-EFGH-JKMN"); got != "/v2/viewer/ABCD-EFGH-JKMN?handoff=1" {
		t.Fatal(got)
	}
}

func TestHandoffSupport(t *testing.T) {
	client := WithHandoff("https://example.org/", nil)
	response := &http.Response{Header: make(http.Header)}

	if client.acceptSocket(response) {
		t.Fatal("通常の接続枠を引き継ぎ用として受け入れました")
	}

	response.Header.Set("Sandwich-Handoff", "v1")

	if !client.acceptSocket(response) {
		t.Fatal("引き継ぎ用の接続枠を受け入れられません")
	}
}
