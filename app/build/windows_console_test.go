package main

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestConsoleKitArchive(t *testing.T) {
	dest := t.TempDir()
	files := consoleSources(dest, t.TempDir())
	want := []string{
		"Sandwich.exe", "SandwichConsoleInput.exe", "SandwichSignInService.exe",
		"SandwichSignInCapture.exe", "install-windows-console-input.ps1",
		"windows-recovery.ps1", noticeName,
	}

	for index := range files {
		files[index].path = filepath.Join(dest, files[index].name)
		if err := os.WriteFile(files[index].path, []byte(files[index].name), privateFile); err != nil {
			t.Fatal(err)
		}
	}

	if err := archiveConsoleKit(dest, files); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(dest, consoleArchive)
	if names := consoleEntries(t, path); !slices.Equal(names, want) {
		t.Fatalf("unexpected kit entries: %v", names)
	}

	files[0].path = filepath.Join(dest, "missing.exe")
	if err := archiveConsoleKit(dest, files); err == nil {
		t.Fatal("archive succeeded with a missing executable")
	}

	if names := consoleEntries(t, path); !slices.Equal(names, want) {
		t.Fatalf("previous valid kit was replaced: %v", names)
	}
}

func consoleEntries(t *testing.T, path string) []string {
	t.Helper()

	archive, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = archive.Close() }()

	names := make([]string, 0, len(archive.File))
	for _, entry := range archive.File {
		content, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}

		contents, readErr := io.ReadAll(content)
		if err := content.Close(); err != nil || readErr != nil || string(contents) != entry.Name {
			t.Fatalf("incomplete entry: %s, read=%v, close=%v", entry.Name, readErr, err)
		}

		names = append(names, entry.Name)
	}

	return names
}
