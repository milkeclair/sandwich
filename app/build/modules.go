package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var noticeFile = regexp.MustCompile(`(?i)^(licen[cs]e(\.(txt|md))?|notice(\.txt)?|copying)$`)

func (list licenses) collect(name, dir string) error {
	files, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	var parts []string

	for _, file := range files {
		if !noticeFile.MatchString(file.Name()) {
			continue
		}

		part, err := text(filepath.Join(dir, file.Name()))
		if err != nil {
			return err
		}

		parts = append(parts, part)
	}

	if len(parts) > 0 {
		list[name] = strings.Join(parts, "\n")
	}

	return nil
}

const packages = `{{range .CgoPkgConfig}}{{if eq . "freerdp3"}}freerdp3{{"\n"}}{{end}}{{end}}{{$dir := .Dir}}{{with .Module}}{{if and (not .Main) (ne .Path "github.com/milkeclair/sandwich/signaling")}}{{.Path}}@{{.Version}}{{"\t"}}{{.Dir}}{{"\t"}}{{$dir}}{{end}}{{end}}`

func dependencies(target string) (string, error) {
	system, arch, _ := strings.Cut(target, "/")
	cmd := exec.CommandContext(context.Background(), "go", "list", "-deps", "-tags", "production,freerdp", "-f", packages, ".")
	cmd.Env = append(os.Environ(), "GOOS="+system, "GOARCH="+arch, "CGO_ENABLED=1")
	cmd.Stderr = os.Stderr
	output, err := cmd.Output()

	return string(output), err
}

func (list licenses) modules() (bool, error) {
	root, err := exec.CommandContext(context.Background(), "go", "env", "GOROOT").Output()
	if err != nil {
		return false, err
	}

	if err := list.collect("Go runtime", strings.TrimSpace(string(root))); err != nil {
		return false, err
	}

	seen := map[string]bool{}
	var usesRDP bool

	for _, target := range []string{"darwin/arm64", "windows/amd64", "linux/amd64", "android/arm64"} {
		entries, err := dependencies(target)
		if err != nil {
			return false, err
		}

		found, err := list.scan(entries, seen)
		if err != nil {
			return false, err
		}

		usesRDP = usesRDP || found
	}

	return usesRDP, nil
}

func (list licenses) scan(entries string, seen map[string]bool) (bool, error) {
	var usesRDP bool

	for line := range strings.SplitSeq(entries, "\n") {
		line = strings.TrimSpace(line)
		if line == "freerdp3" {
			usesRDP = true
			continue
		}

		if line != "" {
			if err := list.module(line, seen); err != nil {
				return false, err
			}
		}
	}

	return usesRDP, nil
}

func (list licenses) module(line string, seen map[string]bool) error {
	parts := strings.Split(line, "\t")
	if len(parts) != tripleSize {
		return errLicense
	}

	name, base, folder := parts[0], parts[1], parts[2]
	if _, ok := list[name]; !ok {
		if err := list.collect(name, base); err != nil {
			return err
		}

		if list[name] == "" {
			return errLicense
		}
	}

	// 依存モジュールの中で別の通知が必要なパッケージも含める。
	for dir := folder; dir != base && !seen[dir]; dir = filepath.Dir(dir) {
		relative, err := filepath.Rel(base, dir)
		if err != nil || !filepath.IsLocal(relative) || filepath.Dir(dir) == dir {
			return errLicense
		}

		seen[dir] = true
		if err := list.collect(name+"/"+filepath.ToSlash(relative), dir); err != nil {
			return err
		}
	}

	return nil
}
