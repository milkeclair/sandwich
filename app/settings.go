package main

import (
	_ "embed"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

//go:embed ui/setup.html
var setupPage string

const (
	privateDir  = 0o700
	privateFile = 0o600
)

func address(value string) string {
	raw := strings.TrimSpace(value)
	target, err := url.Parse(raw)
	if err != nil || target.Hostname() == "" || target.User != nil || target.Opaque != "" || strings.ContainsAny(raw, "?#%\\") || strings.Trim(target.Path, "/") != "" || len(target.Path) > 1 {
		return ""
	}
	if target.Scheme != "https" && target.Scheme != "wss" {
		return ""
	}
	host := strings.ToLower(target.Host)
	host = strings.TrimSuffix(host, ":443")
	return "https://" + host + "/"
}

func configured(file, preset string) string {
	raw, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		target := address(preset)
		if target == "" || save(file, target) != nil {
			return ""
		}
		return target
	}
	if err != nil {
		return ""
	}
	return address(string(raw))
}

func save(file, target string) error {
	if err := os.MkdirAll(filepath.Dir(file), privateDir); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(target), privateFile)
}
