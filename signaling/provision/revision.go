package provision

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

func (w Worker) revision() string {
	build := w.Build
	if build == "" {
		build = "0"
	}
	w.Build = ""
	data, _ := json.Marshal(w)
	return fmt.Sprintf("%s.%x", build, sha256.Sum256(data))
}

func (w Worker) compare(remote string) (available, allowed bool) {
	build, digest, ok := strings.Cut(remote, ".")
	hash, err := hex.DecodeString(digest)
	if !ok || err != nil || len(hash) != sha256.Size || digest != strings.ToLower(digest) {
		return false, false
	}
	local, bundled, _ := strings.Cut(w.revision(), ".")
	current, err := strconv.ParseUint(build, 10, 64)
	if err != nil || strconv.FormatUint(current, 10) != build {
		return false, false
	}
	next, err := strconv.ParseUint(local, 10, 64)
	if err != nil || next < current {
		return false, false
	}
	return next > current && digest != bundled, next > current || digest == bundled || next == 0
}

func (w Worker) Available(ctx context.Context, origin string) bool {
	return w.available(ctx, origin, client())
}

func (w Worker) available(ctx context.Context, origin string, h *http.Client) bool {
	domain, err := hostname(strings.TrimSuffix(strings.TrimPrefix(origin, "https://"), "/"))
	if err != nil || origin != "https://"+domain+"/" {
		return false
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+domain+resume, nil)
	if err != nil {
		return false
	}
	res, err := h.Do(req)
	if err != nil {
		return false
	}
	res.Body.Close()
	if res.StatusCode != http.StatusBadRequest || res.Header.Get("Sandwich-Resume") != "v1" {
		return false
	}
	available, _ := w.compare(res.Header.Get("Sandwich-Revision"))
	return available
}
