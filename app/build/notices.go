package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type licenses map[string]string

const (
	rdpName  = "FreeRDP / WinPR / OpenSSL"
	baseline = "build/licenses/hashes.json"
)

func text(file string) (string, error) {
	raw, err := read(file)
	if err != nil {
		return "", err
	}

	if strings.TrimSpace(string(raw)) == "" {
		return "", fmt.Errorf("%s: %w", file, errLicense)
	}

	return string(raw), nil
}

func (list licenses) bundled() error {
	files := map[string]string{
		"NVIDIA NVENC API header": "build/licenses/nvenc.txt",
		"Sandwich":                "../LICENSE", "libopus 1.6.1": "build/licenses/opus.txt", "AppImage": "build/licenses/appimage.txt",
		"libvpx and libyuv": "build/licenses/vp9.txt", "winpthreads (MinGW-w64)": "build/licenses/winpthreads.txt",
	}
	for name, file := range files {
		content, err := text(file)
		if err != nil {
			return err
		}

		list[name] = content
	}

	if !strings.HasPrefix(list["Sandwich"], "MIT License\n") {
		return errLicense
	}

	if err := list.android(); err != nil {
		return err
	}

	return list.linux()
}

func (list licenses) frontend() error {
	lock, err := read("frontend/package-lock.json")
	if err != nil {
		return err
	}

	var parsed struct {
		Packages map[string]struct {
			Version string
			Dev     bool
		}
	}
	if err := json.Unmarshal(lock, &parsed); err != nil {
		return err
	}

	for path, pkg := range parsed.Packages {
		if path == "" || pkg.Dev {
			continue
		}

		if !filepath.IsLocal(path) {
			return errLicense
		}

		name := strings.TrimPrefix(path, "node_modules/") + "@" + pkg.Version
		if err := list.collect(name, filepath.Join("frontend", path)); err != nil {
			return err
		}

		if list[name] == "" {
			return fmt.Errorf("%s: %w", name, errLicense)
		}
	}

	return nil
}

func (list licenses) verify(target string) error {
	hashes := map[string]string{}
	for name, license := range list {
		hashes[name] = digest([]byte(license))
	}

	if target == "--list" {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")

		return encoder.Encode(hashes)
	}

	raw, err := read(baseline)
	if err != nil {
		return err
	}

	var approved map[string]string
	if err := json.Unmarshal(raw, &approved); err != nil {
		return err
	}

	if !maps.Equal(hashes, approved) {
		for name, hash := range hashes {
			if approved[name] != hash {
				return fmt.Errorf("%s: %w", name, errLicense)
			}
		}

		return errLicense
	}

	return nil
}

func notices(target string) error {
	list := licenses{}
	if err := list.bundled(); err != nil {
		return err
	}

	if err := list.frontend(); err != nil {
		return err
	}

	usesRDP, err := list.modules()
	if err != nil {
		return err
	}

	if err := list.verify(target); err != nil {
		return err
	}

	if target == "--list" || target == "--check" {
		return nil
	}

	if !usesRDP {
		delete(list, rdpName)
	}

	return list.write(target)
}

func (list licenses) write(target string) error {
	lines := []string{"Sandwich\n" + list["Sandwich"]}
	delete(list, "Sandwich")

	names := slices.SortedFunc(maps.Keys(list), func(a, b string) int {
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	})
	for _, name := range names {
		lines = append(lines, name+"\n"+list[name])
	}

	return write(target, []byte(strings.Join(lines, "\n\n")))
}
