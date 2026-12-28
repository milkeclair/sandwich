package input

import (
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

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
