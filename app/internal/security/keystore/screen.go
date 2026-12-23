package keystore

import "crypto/ed25519"

// Screen は端末の登録ごとに画面共有の復元情報を保護する。
type Screen struct {
	Key   ed25519.PrivateKey
	Scope string
}

// Seal は保存先の登録に結び付けて暗号化します。
func (s Screen) Seal(value string) ([]byte, error) {
	block, err := storageBlock(s.Key, "sandwich/screencast/v1")
	if err != nil {
		return nil, err
	}

	ticket := []byte(value)
	defer clear(ticket)

	return encrypt(block, record{plaintext: ticket, scope: []byte(s.Scope)})
}

// Open は同じ登録で保護した情報だけを復号します。
func (s Screen) Open(sealed []byte) (string, error) {
	box, err := storageBox(s.Key, "sandwich/screencast/v1")
	if err != nil {
		return "", err
	}

	ticket, err := box.Open(nil, nil, sealed, []byte(s.Scope))
	if err != nil {
		return "", ErrLocked
	}
	defer clear(ticket)

	return string(ticket), nil
}
