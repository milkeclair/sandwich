package provision

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func invalid(t *testing.T, env map[string]string, want string) {
	t.Helper()
	_, err := settings(func(key string) (string, bool) { v, ok := env[key]; return v, ok })
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatal(err)
	}
}
func defaults() map[string]string {
	return map[string]string{"SANDWICH_DOMAIN": host, "SANDWICH_EMAILS": "a@example.org, b@example.org"}
}
func TestEmpty(t *testing.T) { invalid(t, map[string]string{"SANDWICH_DOMAIN": host}, "EMAILS") }
func TestURL(t *testing.T) {
	env := defaults()
	env["SANDWICH_DOMAIN"] = "https://example.org/"
	invalid(t, env, "DOMAIN")
}
func TestNoPolicy(t *testing.T) {
	env := defaults()
	env["SANDWICH_WORKER"] = "desk"
	invalid(t, env, "POLICY")
}
func TestNoWorker(t *testing.T) {
	env := defaults()
	env["SANDWICH_POLICY"] = "Desktop users"
	invalid(t, env, "WORKER")
}
func TestOption(t *testing.T) {
	env := defaults()
	env["SANDWICH_WORKER"] = "--help"
	env["SANDWICH_POLICY"] = "users"
	invalid(t, env, "WORKER")
}
func TestBlank(t *testing.T) {
	env := defaults()
	env["SANDWICH_WORKER"] = "desk"
	env["SANDWICH_POLICY"] = " "
	invalid(t, env, "POLICY")
}
func TestUnbound(t *testing.T) {
	m := map[string]any{}
	if err := live(sample()).bind(m, "desk", "", false); err != nil || m["services"] != nil {
		t.Fatal(err, m)
	}
}
func files() inventory {
	i := live(sample())
	i.scripts = append(i.scripts, script{"desk-files"})
	return i
}
func TestBinding(t *testing.T) {
	m := map[string]any{}
	if err := files().bind(m, "desk", "desk-files", true); err != nil {
		t.Fatal(err)
	}
	s := m["services"].([]map[string]string)
	if len(s) != 1 || s[0]["service"] != "desk-files" || s[0]["binding"] != "UPDATES" {
		t.Fatal(s)
	}
}
func TestSelf(t *testing.T) {
	if files().bind(map[string]any{}, "desk", "desk", true) == nil {
		t.Fatal("自身")
	}
}
func TestUnknown(t *testing.T) {
	if files().bind(map[string]any{}, "desk", "unknown", true) == nil {
		t.Fatal("存在しないサービス")
	}
}
func TestPublic(t *testing.T) {
	i := files()
	i.domains = append(i.domains, route{host, "desk-files", "production"})
	if i.bind(map[string]any{}, "desk", "desk-files", true) == nil {
		t.Fatal("公開先")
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
func probe(f transport) error { h := client(); h.Transport = f; return verify(host, h) }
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
func TestUpdates(t *testing.T) {
	if probe(func(r *http.Request) *http.Response {
		res := protected(r)
		if strings.HasPrefix(r.URL.Path, "/updates/") {
			res.Header.Set("WWW-Authenticate", `Bearer resource_metadata="https://other.example.org/.well-known/cloudflare-access-protected-resource`+r.URL.EscapedPath()+`"`)
		}
		return res
	}) == nil {
		t.Fatal("別の転送先")
	}
}
func TestReadOnly(t *testing.T) {
	t.Chdir("..")
	h := client()
	h.Transport = transport(func(r *http.Request) *http.Response {
		if r.Method != "GET" {
			t.Fatal(r.Method)
		}
		res := reply(200)
		result := "[]"
		if r.URL.Path == "/client/v4/zones" {
			result = `[{"id":"example","account":{"id":"account"},"status":"active"}]`
		}
		res.Body = io.NopCloser(strings.NewReader(`{"success":true,"result":` + result + "}"))
		return res
	})
	if err := (api{token: "test", http: h}).process(sample(), false); err != nil {
		t.Fatal(err)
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
