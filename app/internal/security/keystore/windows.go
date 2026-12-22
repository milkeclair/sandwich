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

func protect(data []byte, save bool) ([]byte, error) {
	if len(data) == 0 || len(data) > 65536 {
		return nil, ErrLocked
	}
	in := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var out windows.DataBlob
	var err error
	if save {
		err = windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	} else {
		err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	}
	if err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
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
		seed := make([]byte, ed25519.SeedSize)
		defer clear(seed)
		rand.Read(seed)
		wrapped, err := protect(seed, true)
		if err != nil {
			return nil, err
		}
		f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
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
	if err != nil {
		return nil, err
	}
	seed, err := protect(raw, false)
	defer clear(seed)
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, ErrLocked
	}
	return ed25519.NewKeyFromSeed(seed), nil
}
