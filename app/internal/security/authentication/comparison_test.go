package authentication

import (
	"crypto/ed25519"
	"regexp"
	"testing"
)

const (
	site   = "https://example.org/"
	local  = "12345678-1234-4234-8234-123456789012"
	remote = "12345678-1234-4234-8234-123456789013"
)

func signingKey(t *testing.T) ed25519.PrivateKey {
	t.Helper()

	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	return key
}

type trial struct {
	host, viewer ed25519.PrivateKey
	invite       *Invitation
	reply        *Reply
	proof        Proof
}

func begin(t *testing.T) trial {
	t.Helper()
	host, viewer := signingKey(t), signingKey(t)

	invite, commit, err := Invite(Offer{Origin: site, Viewer: Identity(viewer), Target: Identity(host).ID, Nonce: local})
	if err != nil {
		t.Fatal(err)
	}

	reply, proof, err := Accept(Acceptance{Origin: site, Host: host, Viewer: Identity(viewer), Local: remote, Remote: local, Commit: commit, Known: false})
	if err != nil {
		t.Fatal(err)
	}

	return trial{host, viewer, invite, reply, proof}
}

func (p trial) reveal(t *testing.T) (Proof, string) {
	t.Helper()

	proof, code, err := p.invite.Reveal(Disclosure{Viewer: p.viewer, Host: Identity(p.host), Remote: remote, Proof: p.proof, Known: false})
	if err != nil {
		t.Fatal(err)
	}

	return proof, code
}

func TestSameCode(t *testing.T) {
	p := begin(t)
	proof, viewer := p.reveal(t)

	host, err := p.reply.Confirm(proof)
	if err != nil {
		t.Fatal(err)
	}

	if host != viewer {
		t.Fatal("両端のコードが異なる")
	}
}

func TestGroups(t *testing.T) {
	_, code := begin(t).reveal(t)
	if !regexp.MustCompile("^[0-9]{3} [0-9]{3} [0-9]{3}$").MatchString(code) {
		t.Fatal("9桁を3桁ずつ区切っていない")
	}
}

func TestHostChanged(t *testing.T) {
	p := begin(t)

	_, _, err := p.invite.Reveal(Disclosure{Viewer: p.viewer, Host: Identity(signingKey(t)), Remote: remote, Proof: p.proof, Known: false})
	if err == nil {
		t.Fatal("指定した端末と異なるホストを受理した")
	}
}

func TestChangedCommitment(t *testing.T) {
	pair := begin(t)

	_, proof, err := Accept(Acceptance{Origin: site, Host: pair.host, Viewer: Identity(pair.viewer), Local: remote, Remote: local, Commit: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", Known: false})
	if err != nil {
		t.Fatal(err)
	}

	if _, _, err = pair.invite.Reveal(Disclosure{Viewer: pair.viewer, Host: Identity(pair.host), Remote: remote, Proof: proof, Known: false}); err == nil {
		t.Fatal("別のコミットメントに対する応答を受理した")
	}
}

func TestOtherOrigin(t *testing.T) {
	pair := begin(t)

	_, proof, err := Accept(Acceptance{Origin: "https://other.example/", Host: pair.host, Viewer: Identity(pair.viewer), Local: remote, Remote: local, Commit: pair.invite.commit, Known: false})
	if err != nil {
		t.Fatal(err)
	}

	if _, _, err = pair.invite.Reveal(Disclosure{Viewer: pair.viewer, Host: Identity(pair.host), Remote: remote, Proof: proof, Known: false}); err == nil {
		t.Fatal("別の仲介先の応答を受理した")
	}
}
