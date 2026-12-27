//go:build integration

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func singleTarget(t *testing.T, tag string) {
	t.Helper()
	t.Chdir("..")

	app, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	source := filepath.Join(dir, "rdp.go")

	content := "//go:build " + tag + "\n\npackage main\n// #cgo pkg-config: freerdp3\nimport \"C\"\n"
	if err := os.WriteFile(source, []byte(content), privateFile); err != nil {
		t.Fatal(err)
	}

	replaced := map[string]string{filepath.Join(app, "internal/transport/rdp/client.go"): "", filepath.Join(app, "notice.go"): source}

	payload, err := json.Marshal(map[string]map[string]string{"Replace": replaced})
	if err != nil {
		t.Fatal(err)
	}

	overlay := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(overlay, payload, privateFile); err != nil {
		t.Fatal(err)
	}

	t.Setenv("GOFLAGS", `"-overlay=`+overlay+`"`)
	checkNotice(t)
}

func checkNotice(t *testing.T) {
	t.Helper()

	dest := filepath.Join(t.TempDir(), "notices.txt")
	if err := notices(dest); err != nil {
		t.Fatal(err)
	}

	contents, err := text(dest)
	if err != nil {
		t.Fatal(err)
	}

	notice, err := text("build/licenses/rdp.txt")
	if err != nil {
		t.Fatal(err)
	}

	apache, err := text("build/licenses/Apache-2.0.txt")
	if err != nil {
		t.Fatal(err)
	}

	if strings.Count(contents, notice+"\n"+apache) != 1 {
		t.Fatal("FreeRDPの通知を一度だけ収録する")
	}
}

func TestNoticeAndroid(t *testing.T) { singleTarget(t, "android && production && freerdp") }

func TestNoticeDarwin(t *testing.T) { singleTarget(t, "darwin && production && freerdp") }

func TestNoticeWindows(t *testing.T) { singleTarget(t, "windows && production && freerdp") }

func TestNoticeLinux(t *testing.T) { singleTarget(t, "linux && !android && production && freerdp") }

func TestNoticeAll(t *testing.T) {
	t.Chdir("..")
	checkNotice(t)
}
