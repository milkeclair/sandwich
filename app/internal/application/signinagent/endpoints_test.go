//go:build windows && amd64

package signinagent

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestEndpointFailure(t *testing.T) {
	want := errors.New("endpoint failed")

	for _, failConsent := range []bool{false, true} {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		started := make(chan struct{})
		watch := func(ctx context.Context) error {
			close(started)
			<-ctx.Done()

			return nil
		}
		fail := func(ctx context.Context) error {
			<-started

			return want
		}

		recovery, consent := fail, watch
		if failConsent {
			recovery, consent = watch, fail
		}

		if err := watchDesktopEndpoints(ctx, recovery, consent); !errors.Is(err, want) || ctx.Err() != nil {
			t.Fatalf("asymmetric endpoint failure: consent=%t err=%v", failConsent, err)
		}

		cancel()
	}
}
