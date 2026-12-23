package vnc

import (
	"bytes"
	"encoding/binary"
	"io"
)

const (
	version   = "RFB 003.008\n"
	vencrypt  = 19
	x509Plain = 262
)

func negotiate(stream io.ReadWriter) error {
	var banner [12]byte
	if _, err := io.ReadFull(stream, banner[:]); err != nil {
		return err
	}

	if string(banner[:]) != version {
		return ErrSecurity
	}

	if err := write(stream, banner[:]); err != nil {
		return err
	}

	count, err := readByte(stream)
	if err != nil {
		return err
	}

	types := make([]byte, count)
	if _, err := io.ReadFull(stream, types); err != nil {
		return err
	}

	if !bytes.Contains(types, []byte{vencrypt}) {
		return ErrSecurity
	}

	if err := write(stream, []byte{vencrypt}); err != nil {
		return err
	}

	return agreeVersion(stream)
}

func agreeVersion(stream io.ReadWriter) error {
	var revision [2]byte
	if _, err := io.ReadFull(stream, revision[:]); err != nil {
		return err
	}

	if revision != [2]byte{0, 2} {
		return ErrSecurity
	}

	if err := write(stream, revision[:]); err != nil {
		return err
	}

	// VeNCryptは版の承認には0、TLS開始の承認には1を使う。
	if err := expect(stream, 0); err != nil {
		return err
	}

	return selectTLS(stream)
}

func selectTLS(stream io.ReadWriter) error {
	count, err := readByte(stream)
	if err != nil {
		return err
	}

	offered := false

	var mode [4]byte
	for range count {
		if _, err := io.ReadFull(stream, mode[:]); err != nil {
			return err
		}

		if binary.BigEndian.Uint32(mode[:]) == x509Plain {
			offered = true
		}
	}

	if !offered {
		return ErrSecurity
	}

	binary.BigEndian.PutUint32(mode[:], x509Plain)

	if err := write(stream, mode[:]); err != nil {
		return err
	}

	return expect(stream, 1)
}

func readByte(stream io.Reader) (byte, error) {
	var value [1]byte
	_, err := io.ReadFull(stream, value[:])

	return value[0], err
}

func expect(stream io.Reader, want byte) error {
	value, err := readByte(stream)
	if err != nil {
		return err
	}

	if value != want {
		return ErrSecurity
	}

	return nil
}
