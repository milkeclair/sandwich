package update

import (
	"context"
	"testing"
)

const testOrigin = "https://desk.example.org/"

func protected() Feed {
	return Feed{URL: testOrigin + "updates/", accessOrigin: testOrigin}
}

func ticket() (string, error) { return "test.ticket.value", nil }

func TestUpdateBearer(t *testing.T) {
	f := protected().WithAccess(testOrigin, ticket)

	req, err := f.request(context.Background(), target()+".txt")
	if err != nil {
		t.Fatal(err)
	}

	if req.Header.Get("Authorization") != "Bearer test.ticket.value" {
		t.Fatal("認証を確認できません")
	}
}

func TestBinaryBearer(t *testing.T) {
	f := protected().WithAccess(testOrigin, ticket)

	req, err := f.request(context.Background(), target()+".bin")
	if err != nil {
		t.Fatal(err)
	}

	if req.Header.Get("Authorization") != "Bearer test.ticket.value" {
		t.Fatal("更新ファイルに認証がありません")
	}
}

func TestOtherServer(t *testing.T) {
	f := protected().WithAccess("https://elsewhere.example.org/", ticket)
	if _, err := f.request(context.Background(), target()+".txt"); err == nil {
		t.Fatal("設定変更後の認証を使いました")
	}
}

func TestChangedURL(t *testing.T) {
	f := protected().WithAccess(testOrigin, ticket)

	f.URL = "https://other.example.org/updates/"
	if _, err := f.request(context.Background(), target()+".bin"); err == nil {
		t.Fatal("別のホストへ送信します")
	}
}

func TestOutsideUpdates(t *testing.T) {
	f := protected().WithAccess(testOrigin, ticket)
	if _, err := f.request(context.Background(), "../admin"); err == nil {
		t.Fatal("更新対象外のパスです")
	}
}

func TestMissingLogin(t *testing.T) {
	f := protected().WithAccess(testOrigin, func() (string, error) { return "", nil })
	if _, err := f.request(context.Background(), target()+".txt"); err == nil {
		t.Fatal("未認証の要求です")
	}
}

func TestPublicFeed(t *testing.T) {
	f := Feed{URL: testOrigin + "updates/"}

	req, err := f.WithAccess(testOrigin, ticket).request(context.Background(), target()+".bin")
	if err != nil {
		t.Fatal(err)
	}

	if req.Header.Get("Authorization") != "" {
		t.Fatal("不要な認証を付けました")
	}
}
