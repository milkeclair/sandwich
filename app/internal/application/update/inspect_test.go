package update

import (
	"strings"
	"testing"
)

func TestManualUpdate(t *testing.T) {
	feed, index := signed(t, release{platform: target(), build: "10"})
	result := feed.result(feed.parse(index))

	if result != (Inspection{Current: "3", Latest: "10", State: "available"}) {
		t.Fatal(result)
	}
}

func TestManualCurrent(t *testing.T) {
	feed, index := signed(t, release{platform: target(), build: "3"})
	if got := feed.result(feed.parse(index)); got.State != "current" {
		t.Fatal(got)
	}
}

func TestManualTampering(t *testing.T) {
	feed, index := signed(t, release{platform: target(), build: "10"})
	got := feed.result(feed.parse(strings.Replace(index, " 10 ", " 99 ", 1)))

	if got.State != "invalid" || got.Latest != "" {
		t.Fatal("未検証の版を提示しました", got)
	}
}

func TestManualAccess(t *testing.T) {
	feed := protected().WithAccess(testOrigin, func() (string, error) { return "", nil })
	if got := feed.Inspect(t.Context()); got.State != "access" {
		t.Fatal(got)
	}
}

func TestManualOrigin(t *testing.T) {
	feed := protected().WithAccess("https://elsewhere.example.org/", func() (string, error) {
		t.Fatal("異なる接続先で認証を読み込みました")

		return "", nil
	})
	if got := feed.Inspect(t.Context()); got.State != "origin" {
		t.Fatal(got)
	}
}

func TestManualGeneric(t *testing.T) {
	var feed Feed
	if got := feed.Inspect(t.Context()); got.State != "releases" {
		t.Fatal(got)
	}
}
