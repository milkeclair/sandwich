//go:build linux && !android

package wailsapi

import (
	"path/filepath"
	"testing"
	"time"
)

func TestLinuxOverlap(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")
	fixture := competingReceiver(t)
	first := fixture.first
	host := NewHostDevices(first.profile.origin, filepath.Join(first.profile.tickets.Dir, "receiving-stopped"))
	defer host.Close()
	host.profile.tickets.Dir = first.profile.tickets.Dir
	done := make(chan struct{})
	go func() {
		defer close(done)
		time.Sleep(150 * time.Millisecond)
		first.Close()
	}()
	err := host.reserve(t.Context())
	<-done

	if err != nil {
		t.Fatal(err)
	}
}
