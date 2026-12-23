package signaling

import (
	"context"
	"testing"
)

func TestPauseHost(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	client := Client{active: &connection{host: true, cancel: cancel}}
	client.SetPaused(true)

	if ctx.Err() == nil {
		t.Fatal("受付が継続した")
	}
}

func TestPauseViewer(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	client := Client{active: &connection{cancel: cancel}}
	client.SetPaused(true)

	if ctx.Err() != nil {
		t.Fatal("発信が中断された")
	}
}

func TestPausedRetry(t *testing.T) {
	client := Client{}
	client.SetPaused(true)
	const request = `{"ID":"00000000-0000-0000-0000-000000000000","Action":"connect","Path":"/v2/host/ABCD-EFGH-JKMN"}`
	var result string
	client.Handle(request, Window{Reply: func(payload string) { result = payload }})

	if result != `{"ID":"00000000-0000-0000-0000-000000000000","Kind":"close","Data":"paused"}` {
		t.Fatal(result)
	}
}
