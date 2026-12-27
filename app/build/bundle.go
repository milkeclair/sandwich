package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const updatePackage = "github.com/milkeclair/sandwich/app/internal/application/update"

func updateFlags() string {
	key := os.Getenv(keyName)
	if key == "" {
		return ""
	}

	fields := []string{"origin=" + os.Getenv(updateKey), "publicKey=" + key, "version=" + os.Getenv(versionKey)}
	if os.Getenv(accessKey) == "1" {
		fields = append(fields, "accessOrigin="+os.Getenv(originKey))
	}

	prefix := "-X " + updatePackage + "."

	return prefix + strings.Join(fields, " "+prefix)
}

func bundle(args []string) error {
	if len(args) == 0 || len(args) > pairSize || len(args) == pairSize && args[1] != "--intermediate" {
		return errArguments
	}

	if err := checkEdition(os.LookupEnv); err != nil {
		return err
	}

	dest, err := filepath.Abs(args[0])
	if err != nil {
		return err
	}

	if err := ensureDir(dest); err != nil {
		return err
	}

	if err := checkMac(len(args) == pairSize); err != nil {
		return err
	}

	if err := shell("vp9"); err != nil {
		return err
	}

	if err := copyNotices(dest); err != nil {
		return err
	}

	flags := "-s -w " + updateFlags()
	if os.Getenv(editionKey) == privateEdition {
		flags += " -X main.endpoint=" + os.Getenv(originKey) + " -X main.releases=" + os.Getenv(releasesKey)
	}

	return pack(layout{dest: dest, flags: flags}, len(args) == pairSize)
}

func checkMac(intermediate bool) error {
	if runtime.GOOS != macOS {
		return nil
	}

	cert, hasCert := os.LookupEnv("MAC_SIGN_ID")

	_, hasKeychain := os.LookupEnv("MAC_SIGN_KEYCHAIN")
	if intermediate {
		if updateFlags() == "" || hasCert || hasKeychain {
			return errSigning
		}
	} else if updateFlags() != "" && cert == "" {
		return errSigning
	}

	return nil
}

const noticeName = "THIRD_PARTY_NOTICES.txt"

func copyNotices(dest string) error {
	target := filepath.Join(dest, noticeName)
	if err := notices(target); err != nil {
		return err
	}

	first, err := text(target)
	if err != nil {
		return err
	}

	embedded, err := text(filepath.Join("ui", noticeName))
	if err != nil {
		return err
	}

	if first != embedded {
		return errLicense
	}

	return nil
}

func shell(script string, args ...string) error {
	return execute("bash", append([]string{"build/" + script + ".sh"}, args...)...)
}

func execute(name string, args ...string) error {
	switch name {
	case "bash", "plutil", "cp", "hdiutil", "ditto":
	default:
		return errArguments
	}

	cmd := exec.CommandContext(context.Background(), name)
	cmd.Args = append(cmd.Args, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func pack(output layout, intermediate bool) error {
	dest, flags := output.dest, output.flags
	if runtime.GOOS == "windows" {
		return shell("rdp-windows", filepath.Join(dest, "sandwich.exe"), flags+" -H windowsgui")
	}

	root, err := os.MkdirTemp("", "sandwich-")
	if err != nil {
		return err
	}

	defer func() { _ = os.RemoveAll(root) }()

	switch runtime.GOOS {
	case macOS:
		return macBundle(layout{dest: dest, flags: flags, root: root}, intermediate)
	case "linux":
		if err := shell("rdp-linux", filepath.Join(root, "AppRun"), flags); err != nil {
			return err
		}

		return shell("appimage", dest, root)
	default:
		return errArguments
	}
}

type layout struct{ dest, flags, root string }
