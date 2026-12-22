package authentication

import (
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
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

func (a *attempt) exchange(host pairing.Device, nonce, key, binding string) string {
	return record("sandwich/host/v2", a.origin, host.Key, a.viewer.Key, binding, nonce, a.nonce, a.commit, key)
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

func sign(key ed25519.PrivateKey, public, payload string, known bool) Proof {
	return Proof{known, public, base64.RawURLEncoding.EncodeToString(ed25519.Sign(key, []byte(record(payload, strconv.FormatBool(known)))))}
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
func Invite(origin string, viewer pairing.Device, target, nonce string) (*Invitation, string, error) {
	if _, err := viewer.PublicKey(); err != nil || target == viewer.ID || origin == "" || len(nonce) != 36 {
		return nil, "", pairing.ErrKey
	}

	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, "", err
	}

	a := &attempt{origin: origin, viewer: viewer, nonce: nonce}
	a.secret.Store(key)
	a.commit = a.commitment(target, encode(key))

	return &Invitation{a, target}, a.commit, nil
}

// Accept は双方の端末鍵と乱数、操作側の事前の約束を含めて署名する。
func Accept(origin string, host ed25519.PrivateKey, viewer pairing.Device, local, remote, commit string, known bool) (*Reply, Proof, error) {
	if len(host) != ed25519.PrivateKeySize || origin == "" || len(local) != 36 || len(remote) != 36 || local == remote {
		return nil, Proof{}, pairing.ErrKey
	}

	if _, err := viewer.PublicKey(); err != nil || viewer.ID == Identity(host).ID {
		return nil, Proof{}, pairing.ErrKey
	}

	if _, err := decode(commit, sha256.Size); err != nil {
		return nil, Proof{}, err
	}

	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, Proof{}, err
	}

	a := &attempt{origin: origin, viewer: viewer, nonce: remote, commit: commit}
	a.secret.Store(key)
	pub := encode(key)
	transcript := a.exchange(Identity(host), local, pub, viewer.Binding)

	return &Reply{a, transcript, Identity(host).ID}, sign(host, pub, transcript, known), nil
}

// Reveal はホストの署名を確認したときだけ操作側の一時公開鍵を返す。
func (i *Invitation) Reveal(viewer ed25519.PrivateKey, host pairing.Device, remote string, proof Proof, known bool) (Proof, string, error) {
	// 失敗した場合も同じ一時鍵で別の応答を試せないよう、検証前に取り出す。
	key := i.secret.Swap(nil)
	if key == nil || len(viewer) != ed25519.PrivateKeySize || Identity(viewer) != i.viewer || i.target != host.ID || len(remote) != 36 || i.nonce == remote {
		return Proof{}, "", pairing.ErrKey
	}

	transcript := i.exchange(host, remote, proof.Key, host.Binding)
	if !proof.verify(host, transcript) {
		return Proof{}, "", pairing.ErrKey
	}

	pub := encode(key)
	payload := record("sandwich/viewer/v1", transcript, pub)

	code, err := compare(key, proof.Key, payload)
	if err != nil {
		return Proof{}, "", err
	}

	return sign(viewer, pub, payload, known), code, nil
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

	return compare(key, proof.Key, payload)
}

func compare(key *ecdh.PrivateKey, peer, payload string) (string, error) {
	const keyBytes = 32

	raw, err := decode(peer, keyBytes)
	if err != nil {
		return "", err
	}

	public, err := ecdh.X25519().NewPublicKey(raw)
	if err != nil {
		return "", pairing.ErrKey
	}

	shared, err := key.ECDH(public)
	if err != nil {
		return "", pairing.ErrKey
	}
	defer clear(shared)
	info := record("sandwich/check/v1", payload)

	encoded, err := hkdf.Key(sha256.New, shared, nil, info, sha256.Size)
	if err != nil {
		return "", err
	}
	defer clear(encoded)
	const codes = 1_000_000_000
	// 32ビットの範囲で各コードの出現回数をそろえる。
	const limit = (math.MaxUint32 + 1) / codes * codes

	for len(encoded) >= 4 {
		value := binary.BigEndian.Uint32(encoded)
		if value < limit {
			digits := fmt.Sprintf("%09d", value%codes)

			return digits[:3] + " " + digits[3:6] + " " + digits[6:], nil
		}

		encoded = encoded[4:]
	}

	return "", pairing.ErrKey
}
