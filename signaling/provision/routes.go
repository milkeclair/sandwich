package provision

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
)

func client() *http.Client {
	return &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

var paths = []string{"/v2/resume", "/", "/v2/resume/", "/v2/host/ABCD-EFGH-JKMN", "/v2/viewer/ABCD-EFGH-JKMN", "/v2/devices", "/v2/devices/challenge", "/v2/devices/enrollment"}

var resourceURL = regexp.MustCompile(`(?i)(?:^Bearer +|, *)resource_metadata="([^"]+)"`)

func login(r *http.Response, target string) bool {
	header := r.Header.Get("WWW-Authenticate")
	scheme, _, _ := strings.Cut(header, " ")
	fields := resourceURL.FindStringSubmatch(header)
	if r.Header.Get("Location") != "" || r.StatusCode != http.StatusUnauthorized || !strings.EqualFold(scheme, "Bearer") || len(fields) != 2 {
		return false
	}
	return fields[1] == target
}
func verify(raw string, h *http.Client, expected string) error {
	domain, err := hostname(raw)
	if err != nil {
		return err
	}
	for _, path := range paths {
		r, err := h.Get("https://" + domain + path)
		if err != nil {
			return err
		}
		r.Body.Close()
		if path == "/v2/resume" {
			if expected != "" && r.Header.Get("Sandwich-Revision") != expected {
				return fmt.Errorf("仲介サーバーに %s が反映されていません", expected)
			}
			if r.StatusCode != 400 || r.Header.Get("Sandwich-Resume") != "v1" {
				return fmt.Errorf("%s で受信再開を確認できません", path)
			}
		} else if !login(r, "https://"+domain+"/.well-known/cloudflare-access-protected-resource"+path) {
			return fmt.Errorf("%s で Access のログイン要求を確認できません", path)
		}
	}
	return nil
}
