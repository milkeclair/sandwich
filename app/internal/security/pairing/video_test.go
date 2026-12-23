package pairing

import (
	"path/filepath"
	"strings"
	"testing"
)

func videoStore(t *testing.T, path string) Store {
	t.Helper()

	store := open(t, path)
	if err := store.Register(t.Context(), sample); err != nil {
		t.Fatal(err)
	}

	return store
}

func TestVideoRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "端末.db")
	store := videoStore(t, path)

	settings := Video{Resolution: "720", FPS: 60}
	if err := store.SaveVideo(t.Context(), sample, settings); err != nil {
		t.Fatal(err)
	}

	if err := store.DB.Close(); err != nil {
		t.Fatal(err)
	}

	got, err := open(t, path).Video(t.Context(), sample)
	if err != nil || got != settings {
		t.Fatal(got, err)
	}
}

func TestVideoReplacement(t *testing.T) {
	store := videoStore(t, filepath.Join(t.TempDir(), "端末.db"))
	if err := store.SaveVideo(t.Context(), sample, Video{"0", 60}); err != nil {
		t.Fatal(err)
	}

	next := sample

	next.Binding = strings.Repeat("d", 64)
	if err := store.Register(t.Context(), next); err != nil {
		t.Fatal(err)
	}

	got, err := store.Video(t.Context(), next)
	if err != nil || got != (Video{"auto", 30}) {
		t.Fatal(got, err)
	}
}

func TestVideoRevoke(t *testing.T) {
	store := videoStore(t, filepath.Join(t.TempDir(), "端末.db"))
	if err := store.Revoke(t.Context(), sample); err != nil {
		t.Fatal(err)
	}

	if store.SaveVideo(t.Context(), sample, Video{"720", 60}) == nil {
		t.Fatal("解除後の設定を保存")
	}
}

func TestVideoLimit(t *testing.T) {
	store := videoStore(t, filepath.Join(t.TempDir(), "端末.db"))
	if store.SaveVideo(t.Context(), sample, Video{"999", 30}) == nil {
		t.Fatal("未対応の解像度を保存")
	}
}

func TestVideoRate(t *testing.T) {
	store := videoStore(t, filepath.Join(t.TempDir(), "端末.db"))
	if store.SaveVideo(t.Context(), sample, Video{"auto", 120}) == nil {
		t.Fatal("未対応のFPSを保存")
	}
}
