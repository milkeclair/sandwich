package authentication

import "testing"

func TestChangedHostKey(t *testing.T) {
	p := begin(t)

	p.proof.Key = begin(t).proof.Key
	if _, _, err := p.invite.Reveal(Disclosure{Viewer: p.viewer, Host: Identity(p.host), Remote: remote, Proof: p.proof, Known: false}); err == nil {
		t.Fatal("署名と異なる一時鍵を受理した")
	}
}

func TestChangedViewerKey(t *testing.T) {
	p := begin(t)
	proof, _ := p.reveal(t)

	proof.Key = begin(t).proof.Key
	if _, err := p.reply.Confirm(proof); err == nil {
		t.Fatal("事前に固定した鍵と異なる開示を受理した")
	}
}

func TestUsedInvitation(t *testing.T) {
	p := begin(t)
	p.reveal(t)

	if _, _, err := p.invite.Reveal(Disclosure{Viewer: p.viewer, Host: Identity(p.host), Remote: remote, Proof: p.proof, Known: false}); err == nil {
		t.Fatal("鍵を再開示した")
	}
}

func TestFailedAttempt(t *testing.T) {
	pair := begin(t)

	proof, _ := pair.reveal(t)
	if _, err := pair.reply.Confirm(Proof{}); err == nil {
		t.Fatal("空の応答を受理した")
	}

	if _, err := pair.reply.Confirm(proof); err == nil {
		t.Fatal("失敗した試行を再利用した")
	}
}

func TestChangedSignature(t *testing.T) {
	p := begin(t)
	proof, _ := p.reveal(t)

	proof.Signature = p.proof.Signature
	if _, err := p.reply.Confirm(proof); err == nil {
		t.Fatal("操作側の署名が異なる開示を受理した")
	}
}

func TestUnknownNonce(t *testing.T) {
	p := begin(t)
	if _, _, err := p.invite.Reveal(Disclosure{Viewer: p.viewer, Host: Identity(p.host), Remote: "12345678-1234-4234-8234-123456789014", Proof: p.proof, Known: false}); err == nil {
		t.Fatal("別の接続要求への応答を受理した")
	}
}

func TestSimultaneousReveal(t *testing.T) {
	p := begin(t)
	done := make(chan bool, 2)
	reveal := func() {
		_, _, err := p.invite.Reveal(Disclosure{Viewer: p.viewer, Host: Identity(p.host), Remote: remote, Proof: p.proof, Known: false})
		done <- err == nil
	}
	go reveal()
	go reveal()

	first := <-done
	if first == <-done {
		t.Fatal("同じ招待に対する同時要求の成功が1件ではない")
	}
}

func TestChangedRegistration(t *testing.T) {
	trial := begin(t)

	trial.proof.Known = true
	if _, _, err := trial.invite.Reveal(Disclosure{Viewer: trial.viewer, Host: Identity(trial.host), Remote: remote, Proof: trial.proof, Known: false}); err == nil {
		t.Fatal("すり替えられた登録状態を受け付けた")
	}
}

func TestDifferentRegistration(t *testing.T) {
	p := begin(t)
	host := Identity(p.host)

	host.Binding = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaabbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	if _, _, err := p.invite.Reveal(Disclosure{Viewer: p.viewer, Host: host, Remote: remote, Proof: p.proof, Known: false}); err == nil {
		t.Fatal("異なる登録の組に対する署名が通った")
	}
}
