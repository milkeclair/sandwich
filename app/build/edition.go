package main

import (
	"net/netip"
	"regexp"
	"strconv"
	"strings"
)

const (
	editionKey     = "EDITION"
	originKey      = "DEFAULT_SIGNALING_URL"
	releasesKey    = "RELEASES_URL"
	updateKey      = "UPDATE_URL"
	keyName        = "UPDATE_PUBLIC_KEY"
	versionKey     = "UPDATE_BUILD"
	accessKey      = "UPDATE_ACCESS"
	privateEdition = "private"
)

var (
	labelPattern    = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)
	numericLabel    = regexp.MustCompile(`^([0-9]+|0x[0-9a-f]*)$`)
	releasesPattern = regexp.MustCompile(`^https://github\.com/[a-zA-Z0-9-]+/([a-zA-Z0-9_.-]+)/releases$`)
	feedPattern     = regexp.MustCompile(`^(https://[a-z0-9.-]+/)([a-zA-Z0-9_-]+/)*$`)
	keyPattern      = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

func endpoint(raw string) bool {
	const maxHost = 253

	host, found := strings.CutPrefix(raw, "https://")
	if !found || !strings.HasSuffix(host, "/") {
		return false
	}

	host = strings.TrimSuffix(host, "/")
	if len(host) > maxHost {
		return false
	}

	if addr, err := netip.ParseAddr(host); err == nil {
		return addr.Is4() && addr.String() == host
	}

	labels := strings.Split(host, ".")
	for _, name := range labels {
		if !labelPattern.MatchString(name) {
			return false
		}
	}

	// ブラウザが短縮IPv4等に正規化するホスト名を拒否する。
	return !numericLabel.MatchString(labels[len(labels)-1])
}

func version(raw string) bool {
	const ceiling = 2100000000
	build, err := strconv.ParseUint(raw, 10, 32)

	return err == nil && build > 0 && build <= ceiling && raw == strconv.FormatUint(build, 10)
}

type lookup func(string) (string, bool)

func checkEdition(get lookup) error {
	edition, exists := get(editionKey)
	origin, _ := get(originKey)
	releases, _ := get(releasesKey)

	if edition == privateEdition {
		match := releasesPattern.FindStringSubmatch(releases)
		if !endpoint(origin) || match == nil || match[1] == "." || match[1] == ".." {
			return errOrigin
		}
	} else if exists && edition != "generic" || origin != "" {
		return errOrigin
	}

	return checkUpdates(get, distribution{edition: edition, origin: origin})
}

type distribution struct{ edition, origin string }

func checkUpdates(get lookup, config distribution) error {
	edition, origin := config.edition, config.origin
	feed, hasFeed := get(updateKey)
	key, hasKey := get(keyName)
	build, hasBuild := get(versionKey)
	access, hasAccess := get(accessKey)

	if hasFeed || hasKey || hasBuild {
		match := feedPattern.FindStringSubmatch(feed)
		if edition != privateEdition || match == nil || !endpoint(match[1]) || !keyPattern.MatchString(key) || !version(build) {
			return errUpdate
		}
	}

	if hasAccess && (access != "1" || edition != privateEdition || feed != origin+"updates/") {
		return errAccess
	}

	return nil
}
