package provision

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestAccessDenied(t *testing.T) {
	h := client()
	h.Transport = transport(func(r *http.Request) *http.Response {
		if r.Method != "POST" || r.URL.Path != "/client/v4/zones/zone/access/apps" {
			t.Fatal("拒否後に他の操作が呼ばれました", r.URL.Path)
		}
		res := reply(403)
		res.Body = io.NopCloser(strings.NewReader(`{"errors":[{"code":1010,"message":"sensitive.example.org"}]}`))
		return res
	})
	api := api{http: h, desktop: &bundle{ctx: t.Context(), worker: workerFixture()}}
	z := zone{ID: "zone"}
	z.Account.ID = "account"
	err := api.provision(sample(), z, inventory{}, nil)
	if err == nil || err.Error() != "Cloudflare Access が POST を拒否しました（HTTP 403、コード 1010）。対象ゾーンと OAuth の zone-access.write 権限を確認してください" {
		t.Fatal(err)
	}
}

func TestForbiddenHTML(t *testing.T) {
	err := accessDenied("GET", strings.NewReader("<html>private</html>"))
	if err.Error() != "Cloudflare Access が GET を拒否しました（HTTP 403）。対象ゾーンと OAuth の zone-access.write 権限を確認してください" {
		t.Fatal(err)
	}
}
