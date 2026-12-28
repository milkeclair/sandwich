package provision

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestContinueSetup(t *testing.T) {
	c := sample()
	pending := inventory{scripts: []script{{c.name}}, apps: []app{c.application()}}
	if _, err := pending.inspect(c, true); err != nil {
		t.Fatal(err)
	}
}

func TestUnrelatedWorker(t *testing.T) {
	c := sample()
	pending := inventory{scripts: []script{{c.name}}}
	if _, err := pending.inspect(c, true); err == nil {
		t.Fatal("AccessのないWorkerを更新できます")
	}
}

func TestUpdateKeepsEmails(t *testing.T) {
	h := client()
	h.Transport = transport(func(*http.Request) *http.Response {
		response := reply(200)
		response.Body = io.NopCloser(strings.NewReader(`{"success":true,"result":{"tags":["sandwich-setup-v1"],"bindings":[{"name":"REVISION","type":"plain_text","text":"` + workerFixture().revision() + `"},{"name":"ROOMS","type":"durable_object_namespace"},{"name":"EMAIL","type":"plain_text","text":"a@example.org,b@example.org"},{"name":"ATTEMPTS","type":"ratelimit"}]}}`))
		return response
	})
	api := api{http: h, desktop: &bundle{ctx: t.Context(), worker: workerFixture()}}
	emails, err := api.currentEmails("/example")
	if err != nil || strings.Join(emails, ",") != "a@example.org,b@example.org" {
		t.Fatal(emails, err)
	}
}

func TestUpdateConflict(t *testing.T) {
	c := sample()
	previous := live(c)
	previous.records = []any{"occupied"}
	previous.domains = nil
	if _, err := previous.inspect(c, true); err == nil {
		t.Fatal("DNSの先約があるのに再開できます")
	}
}
