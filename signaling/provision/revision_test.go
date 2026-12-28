package provision

import (
	"net/http"
	"testing"
)

func TestAvailable(t *testing.T) {
	w := workerFixture()
	previous := w.revision()
	w.Build = "2"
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
	if !w.available(t.Context(), "https://"+host+"/", h) {
		t.Fatal("新版の通知がありません")
	}
}
func TestApplicationOnly(t *testing.T) {
	w := workerFixture()
	previous := w.revision()
	w.Build = "2"
	if available, _ := w.compare(previous); available {
		t.Fatal("アプリだけの更新で通知されました")
	}
}
func TestNewerWorker(t *testing.T) {
	w := workerFixture()
	w.Build = "12"
	current := w.revision()
	w.Build = "9"
	if _, allowed := w.compare(current); allowed {
		t.Fatal("古い同梱版への変更が可能です")
	}
}
func TestInvalidRevision(t *testing.T) {
	w := workerFixture()
	w.Build = "3"
	if _, allowed := w.compare("2.bad"); allowed {
		t.Fatal("壊れた版を受理しました")
	}
}
func TestConfigurationChange(t *testing.T) {
	w := workerFixture()
	current := w.revision()
	w.Limit++
	w.Build = "1"
	if available, _ := w.compare(current); !available {
		t.Fatal("配備設定の差分が無視されました")
	}
}
