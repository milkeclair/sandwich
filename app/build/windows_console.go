package main

import (
	"archive/zip"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

const consoleArchive = "sandwich-windows-console-unsigned.zip"

type consoleImage struct {
	name, command, cgo string
}

var consoleImages = [...]consoleImage{
	{name: "SandwichConsoleInput.exe", command: "./cmd/sandwich-console-input", cgo: "0"},
	{name: "SandwichSignInService.exe", command: "./cmd/sandwich-signin-service", cgo: "0"},
	{name: "SandwichSignInCapture.exe", command: "./cmd/sandwich-signin-capture", cgo: "1"},
}

func packWindows(output layout) error {
	host := filepath.Join(output.dest, "sandwich.exe")
	if err := shell("rdp-windows", host, output.flags+" -H windowsgui"); err != nil {
		return err
	}

	stage, err := os.MkdirTemp("", "sandwich-console-")
	if err != nil {
		return err
	}

	defer func() { _ = os.RemoveAll(stage) }()

	for _, image := range consoleImages {
		if err := image.build(stage); err != nil {
			return err
		}
	}

	return archiveConsoleKit(output.dest, consoleSources(output.dest, stage))
}

func (image consoleImage) build(stage string) error {
	target := filepath.Join(stage, image.name)
	cmd := exec.CommandContext(context.Background(), "go", "build", "-p", "1", "-trimpath", "-ldflags", "-s -w -H windowsgui", "-o", target, image.command)
	cmd.Env = append(os.Environ(), "CGO_ENABLED="+image.cgo, "CGO_LDFLAGS="+os.Getenv("CGO_LDFLAGS")+" -static")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

type consoleSource struct{ name, path string }

func consoleSources(dest, stage string) []consoleSource {
	files := []consoleSource{{name: "Sandwich.exe", path: filepath.Join(dest, "sandwich.exe")}}

	for _, image := range consoleImages {
		files = append(files, consoleSource{name: image.name, path: filepath.Join(stage, image.name)})
	}

	for _, script := range []string{"install-windows-console-input.ps1", "windows-recovery.ps1"} {
		files = append(files, consoleSource{name: script, path: filepath.Join("build", script)})
	}

	return append(files, consoleSource{name: noticeName, path: filepath.Join(dest, noticeName)})
}

func archiveConsoleKit(dest string, sources []consoleSource) error {
	file, err := os.CreateTemp(dest, ".sandwich-windows-console-*.zip")
	if err != nil {
		return err
	}

	path := file.Name()
	defer func() { _ = os.Remove(path) }()

	archive := zip.NewWriter(file)

	err = errors.Join(writeConsoleFiles(archive, sources), archive.Close(), file.Close())
	if err != nil {
		return err
	}

	return os.Rename(path, filepath.Join(dest, consoleArchive))
}

func writeConsoleFiles(archive *zip.Writer, sources []consoleSource) error {
	for _, source := range sources {
		entry, err := archive.Create(source.name)
		if err != nil {
			return err
		}

		if err := copyConsoleFile(entry, source.path); err != nil {
			return err
		}
	}

	return nil
}

func copyConsoleFile(dst io.Writer, path string) error {
	source, err := os.Open(path)
	if err != nil {
		return err
	}

	_, err = io.Copy(dst, source)

	return errors.Join(err, source.Close())
}
