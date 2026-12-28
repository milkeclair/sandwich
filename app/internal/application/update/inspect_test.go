package update

import (
	"strings"
	"testing"
)

func TestManualUpdate(t *testing.T) {
	feed, index := signed(t, release{platform: target(), build: "v0.0.10"})
	result := feed.result(feed.parse(index))

	if result != (Inspection{Current: "v0.0.3", Latest: "v0.0.10", State: "available"}) {
		t.Fatal(result)
	}
}

func TestManualCurrent(t *testing.T) {
	feed, index := signed(t, release{platform: target(), build: "v0.0.3"})
	if got := feed.result(feed.parse(index)); got.State != "current" {
		t.Fatal(got)
	}
}

func TestManualTampering(t *testing.T) {
	feed, index := signed(t, release{platform: target(), build: "v0.0.10"})
	got := feed.result(feed.parse(strings.Replace(index, " v0.0.10 ", " v0.0.99 ", 1)))

	if got.State != "invalid" || got.Latest != "" {
		t.Fatal("未検証の版を提示しました", got)
	}
}

func TestManualGeneric(t *testing.T) {
	var feed Feed
	if got := feed.Inspect(t.Context()); got.State != "releases" {
		t.Fatal(got)
	}
}
