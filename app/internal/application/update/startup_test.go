//go:build darwin || (linux && !android)

package update

import (
	"os"
	"path/filepath"
	"testing"
)

func bundle(t *testing.T, body string) string {
	t.Helper()
	app := filepath.Join(t.TempDir(), "sandwich.app")
	file := launcher(app)

	const mode = 0o700
	if err := os.MkdirAll(filepath.Dir(file), mode); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(file, []byte(body), mode); err != nil {
		t.Fatal(err)
	}

	return app
}

func TestEarlyExit(t *testing.T) {
	current := bundle(t, "old")

	next := bundle(t, "#!/bin/sh\nexit 1\n")
	if started, err := replace(t.Context(), replacement{current: current, path: next}); started || err == nil {
		t.Errorf("画面表示前の異常終了を成功と判定")
	}

	got, err := os.ReadFile(launcher(current))
	if err != nil || string(got) != "old" {
		t.Fatal("旧版が復元されていません")
	}
}

func TestReady(t *testing.T) {
	current := bundle(t, "old")

	next := bundle(t, "#!/bin/sh\necho sandwich-ready\n")
	if started, err := replace(t.Context(), replacement{current: current, path: next}); !started || err != nil {
		t.Fatal("起動通知を受け取れません", err)
	}
}

func TestStopped(t *testing.T) {
	t.Setenv("SANDWICH_RESUME", "1")

	next := bundle(t, "#!/bin/sh\n[ \"$SANDWICH_RESUME\" != 1 ] && echo sandwich-ready\n")
	if err := launch(t.Context(), restart{path: launcher(next)}); err != nil {
		t.Fatal("受信停止中の更新で起動元の再開指定が残っています", err)
	}
}

func TestListening(t *testing.T) {
	t.Setenv("SANDWICH_RESUME", "0")

	next := bundle(t, "#!/bin/sh\n[ \"$SANDWICH_RESUME\" = 1 ] && echo sandwich-ready\n")
	if err := launch(t.Context(), restart{path: launcher(next), resume: true}); err != nil {
		t.Fatal("受付中の更新で再開指定が届きません", err)
	}
}
