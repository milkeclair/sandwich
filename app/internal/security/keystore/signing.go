package keystore

import (
	"bytes"
	"crypto/cipher"
	"crypto/ed25519"
	"path/filepath"
)

// Signing は保存済みの本人確認情報とは別の用途でOS鍵を使う。
type Signing struct {
	Dir  string
	Root ed25519.PrivateKey
}

// Generate は登録要求を送る前に保存できるよう、暗号化したシードも返す。
func (s Signing) Generate() (ed25519.PrivateKey, []byte, error) {
	block, err := storageBlock(s.Root, s.scope())
	if err != nil {
		return nil, nil, err
	}

	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		return nil, nil, err
	}

	seed := key.Seed()
	defer clear(seed)

	sealed, err := encrypt(block, record{plaintext: seed})
	if err != nil {
		clear(key)

		return nil, nil, err
	}

	return key, sealed, nil
}

// Open は移行時だけ既存の端末鍵を引き継ぐ。復号失敗時は以前の鍵で署名しない。
func (s Signing) Open(sealed []byte) (ed25519.PrivateKey, error) {
	if len(s.Root) != ed25519.PrivateKeySize {
		return nil, ErrLocked
	}

	if sealed == nil {
		return bytes.Clone(s.Root), nil
	}

	box, err := storageBox(s.Root, s.scope())
	if err != nil {
		return nil, err
	}

	return openSeed(box, sealed)
}

func (s Signing) scope() string { return "sandwich/signing/v1/" + filepath.Base(s.Dir) }

func openSeed(box cipher.AEAD, sealed []byte) (ed25519.PrivateKey, error) {
	seed, err := box.Open(nil, nil, sealed, nil)
	defer clear(seed)

	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, ErrLocked
	}

	return ed25519.NewKeyFromSeed(seed), nil
}
