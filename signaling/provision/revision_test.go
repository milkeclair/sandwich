package provision

import (
	"net/http"
	"testing"
)

func TestAvailable(t *testing.T) {
	w := workerFixture()
	previous := w.revision()
	w.Build = "v0.0.2"
	w.Script += ";"
	h := client()
	h.Transport = transport(func(req *http.Request) *http.Response {
		if req.URL.String() != "https://"+host+resume || req.Method != "GET" || len(req.Header) != 0 {
			t.Fatal(req.URL)
		}
		res := protected(req)
		res.Header.Set("Sandwich-Revision", previous)
		return res
	})
	if w.available(t.Context(), "https://"+host+"/", h) != previous {
		t.Fatal("新版の通知がありません")
	}
}
func TestSameWorker(t *testing.T) {
	w := workerFixture()
	w.Build = "v1.2.3"
	if available, _ := w.compare(w.revision()); available {
		t.Fatal("同じ版で通知されました")
	}
}
func TestNewerWorker(t *testing.T) {
	w := workerFixture()
	w.Build = "v0.0.12"
	current := w.revision()
	w.Build = "v0.0.9"
	if _, allowed := w.compare(current); allowed {
		t.Fatal("古い同梱版への変更が可能です")
	}
}
func TestInvalidRevision(t *testing.T) {
	w := workerFixture()
	w.Build = "v0.0.3"
	if _, allowed := w.compare("2.bad"); allowed {
		t.Fatal("壊れた版を受理しました")
	}
}
func TestApplicationOnly(t *testing.T) {
	w := workerFixture()
	current := w.revision()

	w.Build = "v0.0.1"
	if available, _ := w.compare(current); !available {
		t.Fatal("同じソースでも版が異なれば通知が必要です")
	}
}

func TestVerifyDeployment(t *testing.T) {
	h := client()
	h.Transport = transport(func(req *http.Request) *http.Response {
		res := protected(req)
		res.Header.Set("Sandwich-Revision", "v0.9.0")
		return res
	})
	if verify(host, h, "v0.10.0") == nil {
		t.Fatal("古い配備を成功と判定しました")
	}
}
