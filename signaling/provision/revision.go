package provision

import (
	"context"
	"net/http"
	"strings"

	"github.com/milkeclair/sandwich/signaling/version"
)

func (w Worker) revision() string {
	if w.Build == "" {
		return "v0.0.0"
	}
	return w.Build
}

func (w Worker) compare(remote string) (available, allowed bool) {
	current := version.Code(remote)
	next := version.Code(w.revision())
	return current > 0 && next > current, current > 0 && next >= current
}

func (w Worker) Available(ctx context.Context, origin string) string {
	return w.available(ctx, origin, client())
}

func (w Worker) available(ctx context.Context, origin string, h *http.Client) string {
	domain, err := hostname(strings.TrimSuffix(strings.TrimPrefix(origin, "https://"), "/"))
	if err != nil || origin != "https://"+domain+"/" {
		return ""
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+domain+resume, nil)
	if err != nil {
		return ""
	}
	res, err := h.Do(req)
	if err != nil {
		return ""
	}
	res.Body.Close()
	if res.StatusCode != http.StatusBadRequest || res.Header.Get("Sandwich-Resume") != "v1" {
		return ""
	}
	remote := res.Header.Get("Sandwich-Revision")
	if available, _ := w.compare(remote); available {
		return remote
	}
	return ""
}
