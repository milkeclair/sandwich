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
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

type managerPoint struct{ X, Y *int32 }

type managerTarget struct {
	Window uint64
	PID    uint32
}

const (
	managerWheelStep         = 120
	administrativeArmTimeout = 30 * time.Second
)

const (
	beginAction     = "begin"
	keepaliveAction = "keepalive"
	textAction      = "text"
	clickAction     = "click"
	rightButton     = "right"
)

type managerAction struct {
	Kind   string
	Share  string
	Point  *managerPoint
	Code   string
	Text   string
	Scroll int
	Target *managerTarget `json:",omitempty"`
}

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
	share, err := waitForShare(channel, reader, session.approved)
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

func waitForShare(channel managerChannel, reader *bufio.Reader, approved func() bool) (string, error) {
	if err := channel.SetDeadline(time.Now().Add(administrativeArmTimeout)); err != nil {
		return "", err
	}

	action, err := readManagerAction(reader)
	if err != nil {
		return "", err
	}

	if action.Kind != beginAction || !approved() {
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

func (action managerAction) valid() bool {
	if action.Kind == beginAction {
		share, err := uuid.Parse(action.Share)

		return err == nil && share != uuid.Nil && share.String() == action.Share &&
			action.Point == nil && action.Code == "" && action.Text == "" && action.Scroll == 0 && action.Target == nil
	}

	if action.Share != "" {
		return false
	}

	if action.Kind == keepaliveAction {
		return action.Point == nil && action.Code == "" && action.Text == "" && action.Scroll == 0 && action.Target == nil
	}

	if action.Target == nil || action.Target.Window == 0 || action.Target.PID == 0 {
		return false
	}

	return action.validTargetAction()
}

func (action managerAction) validTargetAction() bool {
	if action.Kind == textAction {
		return action.Point == nil && action.Code == "" && action.Scroll == 0 && managerText(action.Text)
	}

	if action.Text != "" {
		return false
	}

	hasPoint := action.Point != nil && action.Point.X != nil && action.Point.Y != nil
	switch action.Kind {
	case moveEvent:
		return hasPoint && action.Code == "" && action.Scroll == 0
	case clickAction:
		return hasPoint && action.Scroll == 0 && (action.Code == "left" || action.Code == rightButton)
	case wheelEvent:
		return action.Point == nil && action.Code == "" && action.Scroll != 0 &&
			action.Scroll >= -managerWheelStep && action.Scroll <= managerWheelStep
	case keyEvent:
		return action.Point == nil && action.Scroll == 0 && managerKey(action.Code)
	}

	return false
}

func managerText(text string) bool {
	if text == "" || !utf8.ValidString(text) || utf8.RuneCountInString(text) > 32 {
		return false
	}

	for _, character := range text {
		if !unicode.IsPrint(character) {
			return false
		}
	}

	return true
}

func managerKey(code string) bool {
	switch code {
	case "Backspace", "Tab", "Enter", "Escape", "Space", "PageUp", "PageDown",
		"End", "Home", "ArrowLeft", "ArrowUp", "ArrowRight", "ArrowDown", "Delete":
		return true
	}

	if len(code) == 4 && code[:3] == "Key" {
		return code[3] >= 'A' && code[3] <= 'Z'
	}

	return len(code) == 6 && code[:5] == "Digit" && code[5] >= '0' && code[5] <= '9'
}
