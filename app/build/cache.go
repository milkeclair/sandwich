package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
)

const manifestFile = "manifest.json"

func cacheRoot(root string) (*os.Root, error) {
	parent, err := os.OpenRoot(filepath.Dir(root))
	if err != nil {
		return nil, err
	}

	defer func() { _ = parent.Close() }()

	info, err := parent.Lstat(filepath.Base(root))
	if err != nil || !info.IsDir() {
		return nil, errCache
	}

	return parent.OpenRoot(filepath.Base(root))
}

func manifest(root string) ([]byte, error) {
	dir, err := cacheRoot(root)
	if err != nil {
		return nil, err
	}

	defer func() { _ = dir.Close() }()
	entries := [][2]string{}

	err = fs.WalkDir(dir.FS(), ".", func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() {
			return nil
		}

		if !entry.Type().IsRegular() {
			return errCache
		}

		if file == manifestFile {
			return nil
		}

		content, err := dir.ReadFile(file)
		if err != nil {
			return err
		}

		entries = append(entries, [2]string{file, digest(content)})

		return nil
	})
	if err != nil {
		return nil, err
	}

	if len(entries) == 0 {
		return nil, errCache
	}

	encoded, err := json.Marshal(entries)

	return append(encoded, '\n'), err
}

func verify(root string) error {
	expected, err := manifest(root)
	if err != nil {
		return err
	}

	saved, err := read(filepath.Join(root, manifestFile))
	if err != nil {
		return err
	}

	if !bytes.Equal(expected, saved) {
		return errCache
	}

	return nil
}

func replace(stage, dest string) error {
	if stage == dest || !keyPattern.MatchString(filepath.Base(dest)) || filepath.Dir(stage) != filepath.Dir(dest) {
		return errCache
	}

	if err := verify(stage); err != nil {
		return err
	}

	parent, err := os.OpenRoot(filepath.Dir(dest))
	if err != nil {
		return err
	}

	defer func() { _ = parent.Close() }()

	if err := parent.RemoveAll(filepath.Base(dest)); err != nil {
		return err
	}

	return parent.Rename(filepath.Base(stage), filepath.Base(dest))
}

func cache(args []string) error {
	if len(args) == tripleSize && args[0] == "install" {
		return replace(filepath.Clean(args[1]), filepath.Clean(args[2]))
	}

	if len(args) != pairSize {
		return errArguments
	}

	root := filepath.Clean(args[1])
	switch args[0] {
	case "key":
		return fingerprint(args[1])
	case "seal":
		return seal(root)
	case "verify":
		return verify(root)
	case "rdp-id":
		content, err := read(filepath.Join(root, manifestFile))
		if err != nil {
			return err
		}

		return printDigest(append([]byte(args[1]), content...))
	default:
		return errArguments
	}
}

func seal(root string) error {
	encoded, err := manifest(root)
	if err != nil {
		return err
	}

	return write(filepath.Join(root, manifestFile), encoded)
}
