package keystore

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/hkdf"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
)

// Tickets はOS保護の端末鍵から保存専用の鍵を分離する。
type Tickets struct {
	Dir string
	Key ed25519.PrivateKey
}

func storageBox(root ed25519.PrivateKey, info string) (cipher.AEAD, error) {
	if len(root) != ed25519.PrivateKeySize {
		return nil, ErrLocked
	}

	seed := root.Seed()
	defer clear(seed)

	key, err := hkdf.Key(sha256.New, seed, nil, info, sha256.Size)
	if err != nil {
		return nil, err
	}
	defer clear(key)

	return openBox(key)
}

func openBox(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	return cipher.NewGCMWithRandomNonce(block)
}

type record struct {
	plaintext []byte
	scope     []byte
}

func encrypt(box cipher.AEAD, input record) ([]byte, error) {
	// nonceはSealが生成して先頭に付ける。呼び出し元の指定が必要な方式では保存できない。
	if box.NonceSize() != 0 {
		return nil, ErrLocked
	}

	return box.Seal(nil, nil, input.plaintext, input.scope), nil
}

const (
	ticketLimit = 128 << 10
	ticketFile  = "access.bin"
)

// Read は未保存なら空文字を返す。復号できない記録は再利用しない。
func (s Tickets) Read() (string, error) {
	if len(s.Key) != ed25519.PrivateKeySize {
		return "", ErrLocked
	}

	file, err := os.Open(filepath.Join(s.Dir, ticketFile))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}

	if err != nil {
		return "", err
	}

	defer func() { _ = file.Close() }()

	box, err := storageBox(s.Key, "sandwich/access/v1/"+filepath.Base(s.Dir))
	if err != nil {
		return "", err
	}

	raw, err := io.ReadAll(io.LimitReader(file, ticketLimit))
	if err != nil {
		return "", err
	}

	plaintext, err := box.Open(nil, nil, raw, nil)
	if err != nil {
		return "", ErrLocked
	}
	defer clear(plaintext)

	return string(plaintext), nil
}

// Write は空文字を指定した場合に保存済みの認証を削除する。
func (s Tickets) Write(value string) error {
	// ログアウトは復号を伴わない。保管先だけを共有する復旧受付には削除も許可しない。
	if len(s.Key) != ed25519.PrivateKeySize {
		return ErrLocked
	}

	target := filepath.Join(s.Dir, ticketFile)
	if value == "" {
		err := os.Remove(target)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}

		return err
	}

	box, err := storageBox(s.Key, "sandwich/access/v1/"+filepath.Base(s.Dir))
	if err != nil {
		return err
	}

	plaintext := []byte(value)
	defer clear(plaintext)

	sealed, err := encrypt(box, record{plaintext: plaintext})
	if err != nil {
		return err
	}

	return s.replace(target, sealed)
}

func (s Tickets) replace(target string, sealed []byte) error {
	file, err := os.CreateTemp(s.Dir, ".access-*")
	if err != nil {
		return err
	}

	defer func() { _ = os.Remove(file.Name()) }()
	_, err = file.Write(sealed)
	closeErr := file.Close()

	if err != nil {
		return err
	}

	if closeErr != nil {
		return closeErr
	}

	return os.Rename(file.Name(), target)
}
