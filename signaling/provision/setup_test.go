package provision

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestSetupWithAccess(t *testing.T) {
	c := sample()
	pending := inventory{apps: []app{c.application()}}
	found, err := pending.inspect(c, false)
	if err != nil || found == nil {
		t.Fatal("Accessの作成後に再開できません", err)
	}
}

func TestSetupWithWorker(t *testing.T) {
	c := sample()
	pending := inventory{scripts: []script{{c.name}}, apps: []app{c.application()}}
	found, err := pending.inspect(c, false)
	if err != nil || found == nil {
		t.Fatal("関連付け前に再開できません", err)
	}
}

func TestUpdateBeforeDomain(t *testing.T) {
	c := sample()
	pending := inventory{scripts: []script{{c.name}}, apps: []app{c.application()}}
	if _, err := pending.inspect(c, true); err == nil || !strings.Contains(err.Error(), "新規構築") {
		t.Fatal("関連付けに必要な操作を案内してください", err)
	}
}

func TestResumeEmailMismatch(t *testing.T) {
	c := sample()
	ready := c.application()
	ready.ID = "setup"
	ready.Destinations = []destination{c.destination()}
	pending := inventory{scripts: []script{{c.name}}, apps: []app{ready}}
	h := client()
	h.Transport = transport(func(r *http.Request) *http.Response {
		if r.Method != "GET" {
			t.Fatal("許可条件が一致する前に書き込みました")
		}
		var data any
		switch r.URL.Path {
		case "/client/v4/zones/zone/access/apps/setup":
			data = ready
		case "/client/v4/zones/zone/access/apps/setup/policies":
			data = ready.Policies
		case "/client/v4/accounts/example/workers/scripts/desk/settings":
			other := sample()
			other.emails = []string{"other@example.org"}
			data = workerFixture().metadata(other, true)
		default:
			t.Fatal(r.URL.Path)
		}
		b, _ := json.Marshal(map[string]any{"success": true, "result": data})
		res := reply(200)
		res.Body = io.NopCloser(strings.NewReader(string(b)))
		return res
	})
	a := api{http: h, desktop: &bundle{ctx: t.Context(), worker: workerFixture()}}
	z := zone{ID: "zone"}
	z.Account.ID = "example"
	if err := a.provision(c, z, pending, &ready); err == nil || !strings.Contains(err.Error(), "許可") {
		t.Fatal(err)
	}
}

func TestWorkerDenied(t *testing.T) {
	h := client()
	h.Transport = transport(func(*http.Request) *http.Response {
		res := reply(403)
		res.Body = io.NopCloser(strings.NewReader(`{"errors":[{"code":10000,"message":"private"}]}`))
		return res
	})
	a := api{http: h, desktop: &bundle{ctx: t.Context(), worker: workerFixture()}}
	err := a.upload(sample(), "/accounts/example", false)
	if err == nil || !strings.Contains(err.Error(), "workers-scripts.admin") || !strings.Contains(err.Error(), "10000") || strings.Contains(err.Error(), "example") || strings.Contains(err.Error(), "private") {
		t.Fatal(err)
	}
}

func TestDomainDenied(t *testing.T) {
	h := client()
	h.Transport = transport(func(*http.Request) *http.Response { return reply(403) })
	a := api{http: h}
	err := a.request("PUT", "/accounts/example/workers/domains", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "workers-routes.write") || strings.Contains(err.Error(), "example") {
		t.Fatal(err)
	}
}

func TestEditorDenied(t *testing.T) {
	h := client()
	h.Transport = transport(func(*http.Request) *http.Response { return reply(403) })
	a := api{http: h, desktop: &bundle{ctx: t.Context(), worker: workerFixture(), update: true}}
	err := a.upload(sample(), "/accounts/example", true)
	if err == nil || !strings.Contains(err.Error(), "workers-scripts.edit") || strings.Contains(err.Error(), "admin") {
		t.Fatal(err)
	}
}
