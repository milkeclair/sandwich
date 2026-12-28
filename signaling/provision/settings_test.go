package provision

import (
	"net/http"
	"testing"
)

func TestEmpty(t *testing.T) {
	if _, err := Plan(host, "", false); err == nil {
		t.Fatal("許可メールが空です")
	}
}
func TestURL(t *testing.T) {
	if _, err := Plan("https://example.org/", "test@example.org", false); err == nil {
		t.Fatal("ホスト名だけを受理してください")
	}
}
func TestDuplicate(t *testing.T) {
	if _, err := Plan(host, "a@example.org, a@example.org", false); err == nil {
		t.Fatal("重複したメールを受理しました")
	}
}

type transport func(*http.Request) *http.Response

func (f transport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req), nil }
func reply(code int) *http.Response {
	return &http.Response{StatusCode: code, Header: http.Header{}, Body: http.NoBody}
}
func protected(req *http.Request) *http.Response {
	if req.URL.Path == "/v2/resume" {
		r := reply(400)
		r.Header.Set("Sandwich-Resume", "v1")
		return r
	}
	r := reply(401)
	r.Header.Set("WWW-Authenticate", `Bearer realm="OAuth", error="invalid_token", resource_metadata="https://`+host+`/.well-known/cloudflare-access-protected-resource`+req.URL.EscapedPath()+`"`)
	return r
}
func probe(f transport) error { h := client(); h.Transport = f; return verify(host, h, "") }
func TestRoutes(t *testing.T) {
	seen := false
	err := probe(func(r *http.Request) *http.Response {
		if r.Method != "GET" || len(r.Cookies()) != 0 || r.URL.Host != host {
			t.Fatal(r.URL)
		}
		seen = seen || r.URL.Path == "/v2/resume/"
		return protected(r)
	})
	if err != nil || !seen {
		t.Fatal(err)
	}
}
func TestRedirect(t *testing.T) {
	if probe(func(*http.Request) *http.Response { return reply(302) }) == nil {
		t.Fatal("ログイン要求")
	}
}
func TestHeader(t *testing.T) {
	if probe(func(*http.Request) *http.Response { return reply(400) }) == nil {
		t.Fatal("ヘッダーなし")
	}
}
func TestDevices(t *testing.T) {
	if probe(func(r *http.Request) *http.Response {
		if r.URL.Path == "/v2/devices" {
			return reply(403)
		}
		return protected(r)
	}) == nil {
		t.Fatal("保護範囲")
	}
}
func TestOtherIssuer(t *testing.T) {
	r := reply(http.StatusUnauthorized)
	r.Header.Set("WWW-Authenticate", `Bearer resource_metadata="https://other.example.org/.well-known/cloudflare-access-protected-resource/"`)
	if login(r, "https://"+host+"/.well-known/cloudflare-access-protected-resource/") {
		t.Fatal("別ホストの認証案内を受理しました")
	}
}

func TestWrongResourcePath(t *testing.T) {
	if probe(func(r *http.Request) *http.Response {
		res := protected(r)
		if r.URL.Path == "/v2/devices" {
			res.Header.Set("WWW-Authenticate", `Bearer resource_metadata="https://`+host+`/.well-known/cloudflare-access-protected-resource/v2/devices/"`)
		}
		return res
	}) == nil {
		t.Fatal("異なるパスの認証要求を受理しました")
	}
}
