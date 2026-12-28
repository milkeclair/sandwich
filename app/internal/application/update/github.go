package update

import (
	"net/http"
	"regexp"
	"strings"
)

const (
	latest = Releases + "/latest/download/"
	assets = "/github-production-release-asset/1500134086/"
)

var releasePath = regexp.MustCompile(`^/milkeclair/sandwich/releases/download/v[0-9]+\.[0-9]+\.[0-9]+/`)

func asset(platform string) string {
	switch platform {
	case "darwin-arm64":
		return "sandwich.zip"
	case "windows-amd64":
		return "sandwich.exe"
	case "android-arm64":
		return "sandwich.apk"
	case "linux-amd64":
		return "sandwich"
	default:
		return ""
	}
}

// GitHubの最新版リンクから同じリポジトリのリリースと署名付きCDN URLへの転送だけを許可する。
func releaseRedirect(req *http.Request, via []*http.Request) error {
	dest := req.URL
	if len(via) == 0 || len(via) > 2 || dest.Scheme != "https" || dest.User != nil || dest.Fragment != "" || dest.RawPath != "" {
		return http.ErrUseLastResponse
	}

	name, ok := strings.CutPrefix(via[0].URL.String(), latest)
	if !ok || !releaseAsset(name) {
		return http.ErrUseLastResponse
	}

	switch dest.Host {
	case "github.com":
		if len(via) == 1 && dest.RawQuery == "" && releasePath.MatchString(dest.Path) && releasePath.ReplaceAllString(dest.Path, "") == name {
			return nil
		}
	case "release-assets.githubusercontent.com":
		suffix, found := strings.CutPrefix(dest.Path, assets)
		if found && suffix != "" && suffix != "." && suffix != ".." && !strings.Contains(suffix, "/") {
			return nil
		}
	}

	return http.ErrUseLastResponse
}

func releaseAsset(name string) bool {
	return name != "" && (name == target()+".txt" || name == asset(target()))
}
