package authentication

import (
	"crypto/ecdh"
	"crypto/ed25519"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

type Offer struct {
	Origin string
	Viewer pairing.Device
	Target string
	Nonce  string
}

type Parties struct {
	Origin string
	Host   ed25519.PrivateKey
	Viewer pairing.Device
}

type Acceptance struct {
	Parties
	Local  string
	Remote string
	Commit string
	Known  bool
}

type Disclosure struct {
	Viewer ed25519.PrivateKey
	Host   pairing.Device
	Remote string
	Proof  Proof
	Known  bool
}

type hostProof struct {
	host    pairing.Device
	nonce   string
	key     string
	binding string
}

type signature struct {
	key     ed25519.PrivateKey
	public  string
	payload string
	known   bool
}

type comparison struct {
	key     *ecdh.PrivateKey
	peer    string
	payload string
}
