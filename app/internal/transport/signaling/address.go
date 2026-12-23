package signaling

import (
	"net/url"
	"strings"
)

// Address は通常受付と復旧受付が比較に使う仲介先を返す。
func Address(value string) string {
	raw := strings.TrimSpace(value)

	target, err := url.Parse(raw)
	if err != nil || target.Hostname() == "" || target.User != nil || target.Opaque != "" || strings.ContainsAny(raw, "?#%\\") || strings.Trim(target.Path, "/") != "" || len(target.Path) > 1 {
		return ""
	}

	if target.Scheme != httpsScheme && target.Scheme != "wss" {
		return ""
	}

	host := strings.ToLower(target.Host)
	host = strings.TrimSuffix(host, ":443")

	return "https://" + host + "/"
}
