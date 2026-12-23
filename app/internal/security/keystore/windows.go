//go:build windows

package keystore

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

type operation uint8

const (
	wrap operation = iota
	unwrap
)

const keyMode = 0o600

func protect(payload []byte, mode operation) ([]byte, error) {
	size := len(payload)
	if size <= 0 || size > 65536 {
		return nil, ErrLocked
	}

	source := windows.DataBlob{Size: uint32(size), Data: &payload[0]}
	var out windows.DataBlob

	var err error
	if mode == wrap {
		err = windows.CryptProtectData(&source, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	} else {
		err = windows.CryptUnprotectData(&source, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	}

	if err != nil {
		return nil, err
	}

	defer func() { _, _ = windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data))) }()
	plain := unsafe.Slice(out.Data, out.Size)
	defer clear(plain)

	return append([]byte(nil), plain...), nil
}

func Load(dir string, create bool) (ed25519.PrivateKey, error) {
	file := filepath.Join(dir, "device.dpapi")

	raw, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		if !create {
			return nil, ErrLocked
		}

		return createKey(file)
	}

	if err != nil {
		return nil, err
	}

	seed, err := protect(raw, unwrap)
	defer clear(seed)

	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, ErrLocked
	}

	return ed25519.NewKeyFromSeed(seed), nil
}

func createKey(file string) (ed25519.PrivateKey, error) {
	seed := make([]byte, ed25519.SeedSize)
	defer clear(seed)
	rand.Read(seed)

	wrapped, err := protect(seed, wrap)
	if err != nil {
		return nil, err
	}

	f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, keyMode)
	if err != nil {
		return nil, err
	}

	_, err = f.Write(wrapped)

	closeErr := f.Close()
	if err != nil || closeErr != nil {
		return nil, ErrLocked
	}

	return ed25519.NewKeyFromSeed(seed), nil
}
