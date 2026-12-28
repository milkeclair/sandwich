//go:build windows && amd64

package consoleagent

import (
	"context"
	"io"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"golang.org/x/sys/windows"
)

const (
	brokerFlag = "--administrative-broker"
	brokerWait = time.Second
)

// ConnectAdministrative uses the helper previously enabled by a local administrator.
func ConnectAdministrative(ctx context.Context, approved func() bool) (input.AdministrativeChannel, error) {
	if ctx.Err() != nil || !approved() {
		return nil, os.ErrPermission
	}

	image, err := openLaunchImages()
	if err != nil {
		return nil, err
	}

	defer func() { _ = image.Close() }()

	pipe, process, err := winconsole.DialBroker()
	if err != nil {
		return nil, err
	}

	defer func() { _ = windows.CloseHandle(process) }()
	defer func() { _ = pipe.Close() }()

	if !image.MatchesProcess(process) || !approved() {
		return nil, os.ErrPermission
	}

	path, err := requestBroker(pipe)
	if err != nil {
		return nil, err
	}

	return connectHelper(ctx, helperEndpoint{path: path, process: process, approved: approved})
}

func requestBroker(pipe *winconsole.ConsolePipe) (string, error) {
	nonce, err := uuid.NewRandom()
	if err != nil {
		return "", err
	}

	if err := pipe.SetWriteDeadline(time.Now().Add(brokerWait)); err != nil {
		return "", err
	}

	if _, err := pipe.Write(nonce[:]); err != nil {
		return "", err
	}

	return winconsole.ConsoleRoundPath(nonce), nil
}

func serveBroker(ctx context.Context) error {
	for ctx.Err() == nil {
		serveBrokerConnection(ctx)

		select {
		case <-ctx.Done():
		case <-time.After(brokerWait):
		}
	}

	return ctx.Err()
}

func serveBrokerConnection(ctx context.Context) {
	pipe, process, err := winconsole.ListenBroker(ctx)
	if err != nil {
		return
	}

	defer func() { _ = windows.CloseHandle(process) }()
	defer func() { _ = pipe.Close() }()

	var nonce uuid.UUID

	if err := pipe.SetDeadline(time.Now().Add(brokerWait)); err != nil {
		return
	}

	if _, err := io.ReadFull(pipe, nonce[:]); err != nil || nonce == uuid.Nil {
		return
	}

	_ = pipe.Close()

	offer := winconsole.PipeLaunch{Path: winconsole.ConsoleRoundPath(nonce)}
	_ = serveHost(ctx, offer, process)
}
