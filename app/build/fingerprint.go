package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const versionFlag = "--version"

type inputs []string

func (list *inputs) file(name string) error {
	content, err := read(name)
	if err != nil {
		return err
	}

	*list = append(*list, name, digest(content))

	return nil
}

func (list *inputs) commands(commands ...[]string) error {
	for _, args := range commands {
		binary, err := exec.LookPath(args[0])
		if err != nil {
			return err
		}

		cmd := exec.CommandContext(context.Background(), binary)
		cmd.Args = append(cmd.Args, args[1:]...)

		output, err := cmd.Output()
		if err != nil {
			return fmt.Errorf("%s: %w", args[0], err)
		}

		*list = append(*list, strings.TrimSpace(string(output)))
	}

	return nil
}

// 任意のコンパイラをキャッシュ判定のためだけに起動せず、実体の変更を追う。
func (list *inputs) compiler(name, standard string) error {
	binary := os.Getenv(name)
	if binary == "" {
		binary = standard
	}

	file, err := exec.LookPath(binary)
	if err != nil {
		return err
	}

	resolved, err := filepath.EvalSymlinks(file)
	if err != nil {
		return err
	}

	*list = append(*list, binary)

	return list.file(resolved)
}

func (list *inputs) toolchain(target string) error {
	switch target {
	case "android":
		if err := list.file(filepath.Join(os.Getenv("ANDROID_NDK_HOME"), "source.properties")); err != nil {
			return err
		}

		return list.file(filepath.Join(os.Getenv("ANDROID_BIN"), "aarch64-linux-android29-clang"))
	case "windows":
		return list.commands([]string{"pacman", "-Q"}, []string{"gcc", versionFlag})
	case macOS:
		if err := list.commands([]string{"xcode-select", "-p"}, []string{"xcrun", "--show-sdk-path"}, []string{"xcrun", "--show-sdk-version"}); err != nil {
			return err
		}
	case "linux":
		if err := list.linuxPackages(); err != nil {
			return err
		}
	default:
		return errArguments
	}

	if err := list.compiler("CC", "cc"); err != nil {
		return err
	}

	return list.compiler("CXX", "c++")
}

func fingerprint(target string) error {
	rdp := target
	if target == macOS {
		rdp = "macos"
	}

	list := inputs{target, runtime.GOOS, runtime.GOARCH, os.Getenv("ImageOS"), os.Getenv("ImageVersion")}
	if err := list.commands([]string{"cmake", versionFlag}, []string{"make", versionFlag}); err != nil {
		return err
	}

	if err := list.toolchain(target); err != nil {
		return err
	}

	for _, option := range []string{"CFLAGS", "CPPFLAGS", "CXXFLAGS", "LDFLAGS", "SDKROOT", "MACOSX_DEPLOYMENT_TARGET", "CMAKE_PREFIX_PATH", "CMAKE_INCLUDE_PATH", "CMAKE_LIBRARY_PATH"} {
		if target != macOS || option != "MACOSX_DEPLOYMENT_TARGET" {
			list = append(list, option, os.Getenv(option))
		}
	}

	for _, name := range []string{"cache.go", "fingerprint.go", "main.go", "native-cache.sh", "cache-key.sh", "rdp-libs.sh", "rdp-" + rdp + ".sh", "vp9.sh", "opus.sh", "Info.plist"} {
		if err := list.file(filepath.Join("build", name)); err != nil {
			return err
		}
	}

	return printDigest([]byte(strings.Join(list, "\x00")))
}

func printDigest(content []byte) error {
	_, err := fmt.Println(digest(content))

	return err
}

func (list *inputs) linuxPackages() error {
	const configured = "/etc/os-release"
	const vendor = "/usr/lib/os-release"
	name := configured

	target, err := os.Readlink(configured)
	if err == nil && !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(configured), target)
	}

	if os.IsNotExist(err) || (err == nil && filepath.Clean(target) == vendor) {
		name = vendor
	}

	if err := list.file(name); err != nil {
		return err
	}

	if _, err := os.Stat("/usr/bin/dpkg-query"); err == nil {
		return list.commands([]string{"dpkg-query", "-W"})
	}

	return list.commands([]string{"uname", "-a"})
}
