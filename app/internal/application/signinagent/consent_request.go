//go:build windows && amd64

package signinagent

import (
	"io"
	"os"

	"github.com/google/uuid"
)

const consentRequestVersion = 1

func WriteConsentRequest(dst io.Writer, share string) error {
	shareID, err := uuid.Parse(share)
	if err != nil || shareID == uuid.Nil || shareID.String() != share {
		return os.ErrInvalid
	}

	var request [17]byte
	request[0] = consentRequestVersion
	copy(request[1:], shareID[:])

	n, err := dst.Write(request[:])
	if err == nil && n != len(request) {
		return io.ErrShortWrite
	}

	return err
}

func ReadConsentRequest(src io.Reader) (uuid.UUID, error) {
	var request [17]byte
	if _, err := io.ReadFull(src, request[:]); err != nil {
		return uuid.Nil, err
	}

	id := uuid.UUID(request[1:])
	if request[0] != consentRequestVersion || id == uuid.Nil {
		return uuid.Nil, os.ErrInvalid
	}

	return id, nil
}
