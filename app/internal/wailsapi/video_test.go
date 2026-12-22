package wailsapi

import (
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func TestVideoSettings(t *testing.T) {
	viewer, req := pendingViewer(t)

	ctx := t.Context()
	if err := viewer.dispatch(ctx, operation{req: req, reply: &result{}, busy: true}); err != nil {
		t.Fatal(err)
	}

	req.Action = "verify"
	if err := viewer.dispatch(ctx, operation{req: req, reply: &result{}, busy: true}); err != nil {
		t.Fatal(err)
	}

	req.Action = "video"

	req.Video = pairing.Video{Resolution: "1080", FPS: 60}
	if err := viewer.dispatch(ctx, operation{req: req, reply: &result{}, busy: true}); err != nil {
		t.Fatal(err)
	}

	req.Action = "register"

	var response result
	if err := viewer.dispatch(ctx, operation{req: req, reply: &response, busy: true}); err != nil {
		t.Fatal(err)
	}

	if response.Video == nil || *response.Video != req.Video {
		t.Fatal(response.Video)
	}
}

func TestVideoBeforeVerification(t *testing.T) {
	viewer, req := pendingViewer(t)
	req.Action = "video"

	req.Video = pairing.Video{Resolution: "1080", FPS: 60}
	if viewer.dispatch(t.Context(), operation{req: req, reply: &result{}, busy: true}) == nil {
		t.Fatal("相手の検証前に設定を更新")
	}
}
