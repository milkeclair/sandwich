package update

import (
	"context"
	"io"
	"net/http"
)

type download struct {
	name  string
	dst   io.Writer
	limit int64
}

func (f Feed) fetch(ctx context.Context, file download) error {
	name, dst, limit := file.name, file.dst, file.limit

	req, err := f.request(ctx, name)
	if err != nil {
		return err
	}

	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

	response, err := client.Do(req)
	if err != nil {
		return errFetch
	}

	defer func() { _ = response.Body.Close() }()

	if f.RequiresAccess() && (response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden || response.StatusCode == http.StatusFound) {
		return errAccess
	}

	if response.StatusCode != http.StatusOK || response.ContentLength > limit {
		return errFetch
	}

	n, err := io.Copy(dst, io.LimitReader(response.Body, limit+1))
	if err != nil || n > limit || n == 0 {
		return errFetch
	}

	return nil
}
