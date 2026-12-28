package provision

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

func workerFixture() Worker {
	return Worker{Script: "export default {}", Date: "2026-12-01", Namespace: "482971", Limit: 60, Period: 60}
}

func TestAccessOverride(t *testing.T) {
	c := sample()
	app := c.application()
	app.Destinations = []destination{c.destination()}
	app.Destinations[0].Overrides[0].Path = "/v2/resume*"
	if c.checkAccess(app) == nil {
		t.Fatal("サブパスまで公開する設定を受け入れました")
	}
}

func TestMissingOAuth(t *testing.T) {
	c := sample()
	app := c.application()
	app.Destinations = []destination{c.destination()}
	app.OAuth.Registration.Loopback = false
	if c.checkAccess(app) == nil {
		t.Fatal("ループバック認可が使えません")
	}
}

func TestUpload(t *testing.T) {
	worker := workerFixture()
	req, err := worker.request("/test", worker.metadata(sample(), false))
	if err != nil {
		t.Fatal(err)
	}
	reader, err := req.MultipartReader()
	if err != nil {
		t.Fatal(err)
	}
	meta, err := reader.NextPart()
	if err != nil || meta.FormName() != "metadata" {
		t.Fatal(err)
	}
	var fields struct {
		Main       string `json:"main_module"`
		Migrations struct {
			Classes []string `json:"new_sqlite_classes"`
		}
		Bindings []struct{ Name, Type string }
	}
	if json.NewDecoder(meta).Decode(&fields) != nil || fields.Main != "index.js" || len(fields.Bindings) != 4 || len(fields.Migrations.Classes) != 1 || fields.Migrations.Classes[0] != "Room" {
		t.Fatal("初回のRoom設定がありません")
	}
	part, err := reader.NextPart()
	if err != nil || part.FileName() != fields.Main || part.Header.Get("Content-Type") != "application/javascript+module" {
		t.Fatal("モジュールがありません")
	}
	script, err := io.ReadAll(part)
	if err != nil || string(script) != worker.Script {
		t.Fatal("スクリプトが異なります")
	}
}

func TestKeepStorage(t *testing.T) {
	if _, ok := workerFixture().metadata(sample(), true)["migrations"]; ok {
		t.Fatal("更新で既存のRoomを再作成します")
	}
}

func TestExtraBinding(t *testing.T) {
	var s workerSettings
	if json.Unmarshal([]byte(`{"tags":["sandwich-setup-v1"],"bindings":[{"name":"ROOMS","type":"durable_object_namespace"},{"name":"EMAIL","type":"plain_text"},{"name":"ATTEMPTS","type":"ratelimit"},{"name":"REVISION","type":"plain_text"},{"name":"UPDATES","type":"service"}]}`), &s) != nil || s.managed() {
		t.Fatal("既存配信設定を上書きします")
	}
}

func TestProvisionSequence(t *testing.T) {
	c := sample()
	ready := c.application()
	ready.ID = "setup"
	ready.Destinations = []destination{c.destination()}
	var requests []string
	h := client()
	h.Transport = transport(func(r *http.Request) *http.Response {
		if r.Header.Get("Authorization") != "Bearer example" || r.URL.Host != "api.cloudflare.com" {
			t.Fatal("管理APIの送信先が違います")
		}
		path := strings.TrimPrefix(r.URL.Path, "/client/v4/")
		var result any = []string{}
		switch r.Method + " " + path {
		case "GET zones":
			result = []map[string]any{{"id": "zone", "status": "active", "account": map[string]string{"id": "example"}}}
		case "GET zones/zone/access/apps/setup":
			result = ready
		case "GET zones/zone/access/apps/setup/policies":
			result = ready.Policies
		case "POST accounts/example/access/apps":
			t.Fatal("ゾーン用の権限でアカウントに作成を要求しました", r.URL.Path)
		case "POST zones/zone/access/apps":
			var sent app
			if json.NewDecoder(r.Body).Decode(&sent) != nil || c.checkAccess(sent) != nil {
				t.Fatal("保護範囲が違います")
			}
			result = ready
		}
		requests = append(requests, r.Method+" "+path)
		b, _ := json.Marshal(map[string]any{"success": true, "result": result})
		res := reply(200)
		res.Body = io.NopCloser(strings.NewReader(string(b)))
		return res
	})
	api := api{token: "example", http: h, desktop: &bundle{ctx: t.Context(), worker: workerFixture()}}
	if err := api.process(c); err != nil {
		t.Fatal(err)
	}
	expected := []string{
		"GET zones",
		"GET zones/zone/dns_records",
		"GET accounts/example/workers/domains",
		"GET accounts/example/workers/scripts",
		"GET zones/zone/access/apps",
		"POST zones/zone/access/apps",
		"GET zones/zone/access/apps/setup",
		"GET zones/zone/access/apps/setup/policies",
		"PUT accounts/example/workers/scripts/desk",
		"POST accounts/example/workers/scripts/desk/subdomain",
		"GET zones/zone/dns_records",
		"GET accounts/example/workers/domains",
		"PUT accounts/example/workers/domains",
	}
	if !slices.Equal(requests, expected) {
		t.Fatal(requests)
	}
}
