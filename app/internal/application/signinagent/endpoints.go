//go:build windows && amd64

package signinagent

import (
	"context"
	"errors"
)

func watchDesktopEndpoints(parent context.Context, recovery, consent func(context.Context) error) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()

	const endpointCount = 2
	results := make(chan error, endpointCount)
	go func() { results <- recovery(ctx) }()
	go func() { results <- consent(ctx) }()

	first := <-results
	cancel()

	return errors.Join(first, <-results)
}
