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

	if !releaseAsset(name) {
		return errInvalid
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latest+name, nil)
	if err != nil {
		return errInvalid
	}

	client := http.Client{CheckRedirect: releaseRedirect}

	response, err := client.Do(req)
	if err != nil {
		return errFetch
	}

	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK || response.ContentLength > limit {
		return errFetch
	}

	n, err := io.Copy(dst, io.LimitReader(response.Body, limit+1))
	if err != nil || n > limit || n == 0 {
		return errFetch
	}

	return nil
}
