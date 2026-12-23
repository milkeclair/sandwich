package authentication

import (
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strconv"
	"sync/atomic"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

// Proof は一時公開鍵と今回の交換に対する端末署名だけを運ぶ。
type Proof struct {
	Known     bool   `json:"known"`
	Key       string `json:"key"`
	Signature string `json:"signature"`
}

type attempt struct {
	secret                atomic.Pointer[ecdh.PrivateKey]
	origin, nonce, commit string
	viewer                pairing.Device
}

// Invitation はホストから最初の応答を受け取るまで操作側が保持する。
type Invitation struct {
	*attempt
	target string
}

// Reply は操作側の一時鍵が開示されるまでホストが保持する。
type Reply struct {
	*attempt
	transcript string
	target     string
}

func record(fields ...string) string {
	encoded, _ := json.Marshal(fields)

	return string(encoded)
}

func (a *attempt) commitment(target, key string) string {
	sum := sha256.Sum256([]byte(record("sandwich/commit/v1", a.origin, target, a.viewer.Key, a.nonce, key)))

	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func (a *attempt) exchange(input hostProof) string {
	return record("sandwich/host/v2", a.origin, input.host.Key, a.viewer.Key, input.binding, input.nonce, a.nonce, a.commit, input.key)
}

func encode(key *ecdh.PrivateKey) string {
	return base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes())
}

func decode(s string, n int) ([]byte, error) {
	enc := base64.RawURLEncoding.Strict()

	b, err := enc.DecodeString(s)
	if err != nil || len(b) != n || enc.EncodeToString(b) != s {
		return nil, pairing.ErrKey
	}

	return b, nil
}

func sign(input signature) Proof {
	payload := record(input.payload, strconv.FormatBool(input.known))
	signed := ed25519.Sign(input.key, []byte(payload))

	return Proof{Known: input.known, Key: input.public, Signature: base64.RawURLEncoding.EncodeToString(signed)}
}

func (p Proof) verify(device pairing.Device, payload string) bool {
	pub, err := device.PublicKey()
	if err != nil {
		return false
	}

	sig, err := decode(p.Signature, ed25519.SignatureSize)

	return err == nil && ed25519.Verify(pub, []byte(record(payload, strconv.FormatBool(p.Known))), sig)
}

// Invite は相手の一時鍵が届く前に操作側の鍵を固定する。
func Invite(input Offer) (*Invitation, string, error) {
	if _, err := input.Viewer.PublicKey(); err != nil || input.Target == input.Viewer.ID || input.Origin == "" || len(input.Nonce) != 36 {
		return nil, "", pairing.ErrKey
	}

	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, "", err
	}

	a := &attempt{origin: input.Origin, viewer: input.Viewer, nonce: input.Nonce}
	a.secret.Store(key)
	a.commit = a.commitment(input.Target, encode(key))

	return &Invitation{a, input.Target}, a.commit, nil
}

// Accept は双方の端末鍵と乱数、操作側の事前の約束を含めて署名する。
func Accept(input Acceptance) (*Reply, Proof, error) {
	if len(input.Host) != ed25519.PrivateKeySize || input.Origin == "" || len(input.Local) != 36 || len(input.Remote) != 36 || input.Local == input.Remote {
		return nil, Proof{}, pairing.ErrKey
	}

	if _, err := input.Viewer.PublicKey(); err != nil || input.Viewer.ID == Identity(input.Host).ID {
		return nil, Proof{}, pairing.ErrKey
	}

	if _, err := decode(input.Commit, sha256.Size); err != nil {
		return nil, Proof{}, err
	}

	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, Proof{}, err
	}

	a := &attempt{origin: input.Origin, viewer: input.Viewer, nonce: input.Remote, commit: input.Commit}
	a.secret.Store(key)
	pub := encode(key)
	transcript := a.exchange(hostProof{host: Identity(input.Host), nonce: input.Local, key: pub, binding: input.Viewer.Binding})

	return &Reply{a, transcript, Identity(input.Host).ID}, sign(signature{key: input.Host, public: pub, payload: transcript, known: input.Known}), nil
}

// Reveal はホストの署名を確認したときだけ操作側の一時公開鍵を返す。
func (i *Invitation) Reveal(input Disclosure) (Proof, string, error) {
	// 失敗した場合も同じ一時鍵で別の応答を試せないよう、検証前に取り出す。
	key := i.secret.Swap(nil)
	if key == nil || len(input.Viewer) != ed25519.PrivateKeySize || Identity(input.Viewer) != i.viewer || i.target != input.Host.ID || len(input.Remote) != 36 || i.nonce == input.Remote {
		return Proof{}, "", pairing.ErrKey
	}

	transcript := i.exchange(hostProof{host: input.Host, nonce: input.Remote, key: input.Proof.Key, binding: input.Host.Binding})
	if !input.Proof.verify(input.Host, transcript) {
		return Proof{}, "", pairing.ErrKey
	}

	pub := encode(key)
	payload := record("sandwich/viewer/v1", transcript, pub)

	code, err := compare(comparison{key: key, peer: input.Proof.Key, payload: payload})
	if err != nil {
		return Proof{}, "", err
	}

	return sign(signature{key: input.Viewer, public: pub, payload: payload, known: input.Known}), code, nil
}

// Confirm は事前の約束と端末署名の両方を確認する。
func (r *Reply) Confirm(proof Proof) (string, error) {
	key := r.secret.Swap(nil)
	if key == nil || r.commitment(r.target, proof.Key) != r.commit {
		return "", pairing.ErrKey
	}

	payload := record("sandwich/viewer/v1", r.transcript, proof.Key)
	if !proof.verify(r.viewer, payload) {
		return "", pairing.ErrKey
	}

	return compare(comparison{key: key, peer: proof.Key, payload: payload})
}
