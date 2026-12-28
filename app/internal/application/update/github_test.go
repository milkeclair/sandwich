package update

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func redirect(t *testing.T, address string) error {
	t.Helper()
	first := httptest.NewRequestWithContext(t.Context(), http.MethodGet, latest+target()+".txt", nil)
	next := httptest.NewRequestWithContext(t.Context(), http.MethodGet, address, nil)

	return releaseRedirect(next, []*http.Request{first})
}

func TestReleaseTag(t *testing.T) {
	if err := redirect(t, Releases+"/download/v1.2.3/"+target()+".txt"); err != nil {
		t.Fatal(err)
	}
}

func TestForeignAsset(t *testing.T) {
	if redirect(t, "https://release-assets.githubusercontent.com/github-production-release-asset/1/asset") == nil {
		t.Fatal("別のリポジトリを許可しました")
	}
}

func TestReleaseHost(t *testing.T) {
	if redirect(t, "https://github.com.example.org/milkeclair/sandwich/releases/download/v1.2.3/"+target()+".txt") == nil {
		t.Fatal("別ホストを許可しました")
	}
}

func TestReleaseFile(t *testing.T) {
	if redirect(t, Releases+"/download/v1.2.3/other.txt") == nil {
		t.Fatal("別のファイルを許可しました")
	}
}

func TestReleasePlaintext(t *testing.T) {
	if redirect(t, "http://release-assets.githubusercontent.com"+assets+"asset") == nil {
		t.Fatal("HTTPを許可しました")
	}
}

type assetTransport struct{ index, content string }

func (tr assetTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Header.Get("Authorization") != "" || req.Header.Get("Cookie") != "" {
		return nil, errInvalid
	}

	response := &http.Response{StatusCode: http.StatusFound, Header: make(http.Header), Body: http.NoBody}

	name := filepath.Base(req.URL.Path)
	switch req.URL.Host {
	case "github.com":
		if strings.HasPrefix(req.URL.String(), latest) {
			response.Header.Set("Location", Releases+"/download/v1.2.3/"+name)
		} else {
			response.Header.Set("Location", "https://release-assets.githubusercontent.com"+assets+name+"?test=1")
		}
	case "release-assets.githubusercontent.com":
		response.StatusCode = http.StatusOK
		if name == target()+".txt" {
			response.Body = io.NopCloser(strings.NewReader(tr.index))
		} else if name == asset(target()) {
			response.Body = io.NopCloser(strings.NewReader(tr.content))
		} else {
			return nil, errInvalid
		}
	default:
		return nil, errInvalid
	}

	return response, nil
}

func releaseFeed(t *testing.T, content string) Feed {
	t.Helper()

	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	body := fmt.Sprintf("sandwich-v1 %s v0.0.42 %x", target(), sha256.Sum256([]byte("release")))
	index := body + "\n" + hex.EncodeToString(ed25519.Sign(key, []byte(body)))
	previous := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previous })
	http.DefaultTransport = assetTransport{index: index, content: content}

	return Feed{Key: hex.EncodeToString(pub), Build: "v0.0.41"}
}

func TestPublicDownload(t *testing.T) {
	feed := releaseFeed(t, "release")

	path := filepath.Join(t.TempDir(), "artifact")
	if _, err := feed.Download(t.Context(), path); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(path)
	if err != nil || string(raw) != "release" {
		t.Fatal("取得内容が一致しません", err)
	}
}

func TestChangedRelease(t *testing.T) {
	feed := releaseFeed(t, "different")
	if _, err := feed.Download(t.Context(), filepath.Join(t.TempDir(), "artifact")); err == nil {
		t.Fatal("異なる内容のファイルを受理しました")
	}
}

func TestPublicInspection(t *testing.T) {
	feed := releaseFeed(t, "release")
	if got := feed.Inspect(t.Context()); got.State != "available" || got.Latest != "v0.0.42" {
		t.Fatal(got)
	}
}
