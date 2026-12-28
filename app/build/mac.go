package main

import (
	"os"
	"path/filepath"
	"strings"
)

func macBundle(paths layout, intermediate bool) error {
	app := filepath.Join(paths.root, "sandwich.app")

	contents := filepath.Join(app, "Contents")
	if err := os.MkdirAll(filepath.Join(contents, "MacOS"), privateDir); err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Join(contents, "Resources"), privateDir); err != nil {
		return err
	}

	if err := shell("rdp-macos", filepath.Join(contents, "MacOS", "sandwich"), paths.flags); err != nil {
		return err
	}

	if err := macResources(paths, contents); err != nil {
		return err
	}

	if !intermediate {
		if err := shell("sign-macos", app); err != nil {
			return err
		}
	}

	if updateFlags() != "" {
		if err := execute("ditto", "-c", "-k", "--keepParent", app, filepath.Join(paths.dest, "sandwich.zip")); err != nil {
			return err
		}
	}

	if intermediate {
		return nil
	}

	return diskImage(paths)
}

func diskImage(paths layout) error {
	dmg := filepath.Join(paths.dest, "sandwich.dmg")
	if err := execute("hdiutil", "create", "-quiet", "-volname", "sandwich", "-srcfolder", paths.root, "-format", "UDZO", dmg); err != nil {
		return err
	}

	return execute("hdiutil", "verify", dmg)
}

func macResources(paths layout, contents string) error {
	if err := execute("cp", filepath.Join(paths.dest, noticeName), filepath.Join(contents, "Resources")); err != nil {
		return err
	}

	if err := execute("cp", "build/Info.plist", contents); err != nil {
		return err
	}

	tag := os.Getenv(versionKey)
	if tag == "" {
		return nil
	}

	number := strings.TrimPrefix(tag, "v")
	if err := execute("plutil", "-replace", "CFBundleShortVersionString", "-string", number, filepath.Join(contents, "Info.plist")); err != nil {
		return err
	}

	return execute("plutil", "-replace", "CFBundleVersion", "-string", number, filepath.Join(contents, "Info.plist"))
}
