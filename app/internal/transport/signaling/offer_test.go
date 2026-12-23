package signaling

import "testing"

func TestOfferAfterSwitch(t *testing.T) {
	client := New("https://example.org/")

	client.active = &connection{host: true, nonce: "new", out: make(chan string, 1)}
	if client.SendOffer("previous", Offer{SDP: "sdp", Signature: "signature"}) || len(client.active.out) != 0 {
		t.Fatal("次の接続へ古い接続情報を送信した")
	}
}

func TestOfferFromWindow(t *testing.T) {
	client := New("https://example.org/")
	const id = "12345678-1234-4234-9234-123456789012"
	client.active = &connection{host: true, id: id, out: make(chan string, 1)}
	client.Handle(`{"ID":"`+id+`","Action":"send","Data":"{\"type\":\"offer\"}"}`, Window{})

	if len(client.active.out) != 0 {
		t.Fatal("画面からの提案をそのまま送信した")
	}
}

func TestOfferQueue(t *testing.T) {
	client := New("https://example.org/")

	client.active = &connection{host: true, nonce: "local", out: make(chan string)}
	if client.SendOffer("local", Offer{SDP: "sdp", Signature: "signature"}) {
		t.Fatal("送信待ちに入らない情報を送信済みとした")
	}
}
