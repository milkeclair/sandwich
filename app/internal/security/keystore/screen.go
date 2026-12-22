package keystore

import "crypto/ed25519"

// Screen は端末の登録ごとに画面共有の復元情報を保護する。
type Screen struct {
	Key   ed25519.PrivateKey
	Scope string
}

// Seal は保存先の登録に結び付けて暗号化します。
func (s Screen) Seal(value string) ([]byte, error) {
	box, err := storageBox(s.Key, "sandwich/screencast/v1")
	if err != nil {
		return nil, err
	}

	data := []byte(value)
	defer clear(data)

	return box.Seal(nil, nil, data, []byte(s.Scope)), nil
}

// Open は同じ登録で保護した情報だけを復号します。
func (s Screen) Open(sealed []byte) (string, error) {
	box, err := storageBox(s.Key, "sandwich/screencast/v1")
	if err != nil {
		return "", err
	}

	data, err := box.Open(nil, nil, sealed, []byte(s.Scope))
	if err != nil {
		return "", ErrLocked
	}
	defer clear(data)

	return string(data), nil
}
