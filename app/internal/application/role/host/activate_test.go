package host

import (
	"context"
	"testing"
)

func TestRegistrationFailure(t *testing.T) {
	host := Session{Register: func(context.Context, string) error { return context.DeadlineExceeded }}
	var event string

	reason := host.activate(t.Context(), testID, func(kind, _ string) { event = kind })
	if reason == "" || event != "blocked" {
		t.Fatal("登録失敗後に共有を開始した")
	}
}

func TestRegistrationOrder(t *testing.T) {
	var registered string
	host := Session{Register: func(_ context.Context, local string) error {
		registered = local

		return nil
	}}
	var sharing bool
	host.activate(t.Context(), testID, func(kind, _ string) {
		sharing = kind == "sharing" && registered == testID
	})

	if !sharing {
		t.Fatal("同じ接続の登録後に共有開始が通知されない")
	}
}

func TestSharingOrder(t *testing.T) {
	var sharing string
	host := Session{
		Register: func(context.Context, string) error { return nil },
		Sharing:  func(id string) { sharing = id },
	}
	host.activate(t.Context(), testID, func(_, _ string) {
		if sharing != testID {
			t.Fatal("共有中の接続を通知する前に画面へ応答した")
		}
	})
}
