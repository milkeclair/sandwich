//go:build windows && amd64

package input

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"time"
)

type managerChannel interface {
	io.ReadCloser
	SetDeadline(time.Time) error
}

type managerSession struct {
	approved func() bool
	apply    func(managerAction) bool
	started  func(string)
	share    string
}

func serveManager(ctx context.Context, channel managerChannel, session managerSession) error {
	defer func() { _ = channel.Close() }()

	if session.approved == nil || session.apply == nil || !session.approved() {
		return os.ErrPermission
	}

	stop := context.AfterFunc(ctx, func() { _ = channel.Close() })
	defer stop()

	const inputLimit = 512
	reader := bufio.NewReaderSize(channel, inputLimit)

	if err := session.arm(channel, reader); err != nil {
		return err
	}

	return session.receive(ctx, channel, reader)
}

func (session managerSession) arm(channel managerChannel, reader *bufio.Reader) error {
	share, err := session.waitForShare(channel, reader)
	if err != nil {
		return err
	}

	if session.share != "" && session.share != share {
		return os.ErrPermission
	}

	if session.started != nil {
		session.started(share)
	}

	return nil
}

func (session managerSession) receive(ctx context.Context, channel managerChannel, reader *bufio.Reader) error {
	for ctx.Err() == nil && session.approved() {
		if err := channel.SetDeadline(time.Now().Add(inputTimeout)); err != nil {
			return err
		}

		action, err := readManagerAction(reader)
		if errors.Is(err, io.EOF) {
			return nil
		}

		if err != nil {
			return err
		}

		if ctx.Err() != nil || !session.approved() || action.Kind == beginAction || !session.apply(action) {
			return os.ErrPermission
		}
	}

	return os.ErrPermission
}

func (session managerSession) waitForShare(channel managerChannel, reader *bufio.Reader) (string, error) {
	if err := channel.SetDeadline(time.Now().Add(administrativeArmTimeout)); err != nil {
		return "", err
	}

	action, err := readManagerAction(reader)
	if err != nil {
		return "", err
	}

	if action.Kind != beginAction || !session.approved() {
		return "", os.ErrPermission
	}

	return action.Share, nil
}

func readManagerAction(reader *bufio.Reader) (managerAction, error) {
	line, err := reader.ReadSlice('\n')
	if err != nil {
		return managerAction{}, err
	}

	var action managerAction
	decoder := json.NewDecoder(bytes.NewReader(line))
	decoder.DisallowUnknownFields()

	var trailing json.RawMessage
	if decoder.Decode(&action) != nil || !errors.Is(decoder.Decode(&trailing), io.EOF) || !action.valid() {
		return managerAction{}, os.ErrInvalid
	}

	return action, nil
}
