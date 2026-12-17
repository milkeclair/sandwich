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

func address(value string) string {
	raw := strings.TrimSpace(value)
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Opaque != "" || strings.ContainsAny(raw, "?#%\\") || strings.Trim(u.Path, "/") != "" || len(u.Path) > 1 {
		return ""
	}
	if u.Scheme != "https" && u.Scheme != "wss" {
		return ""
	}
	host := strings.ToLower(u.Host)
	if strings.HasSuffix(host, ":443") {
		host = strings.TrimSuffix(host, ":443")
	}
	return "https://" + host + "/"
}
func configured(file, preset string) string {
	raw, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return address(preset)
	}
	if err != nil {
		return ""
	}
	return address(string(raw))
}
func save(file, target string) error {
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(target), 0600)
}
