//go:build linux && !android && cgo

package portal

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/godbus/dbus/v5"
)

const (
	outputGrantsPrefix = "screens:"
	restoreVersion     = 4
	untilRevoked       = uint32(2)
)

func (s *Session) persistent(ctx context.Context) bool {
	var version dbus.Variant
	err := s.desktop.CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, "org.freedesktop.portal.ScreenCast", "version").Store(&version)
	number, ok := version.Value().(uint32)

	return err == nil && ok && number >= restoreVersion
}

func (selection Selection) sources() options {
	opts := options{"types": dbus.MakeVariant(uint32(1)), "multiple": dbus.MakeVariant(true)}
	if selection.Save == nil {
		return opts
	}

	opts["persist_mode"] = dbus.MakeVariant(untilRevoked)
	if selection.Token != "" {
		opts["restore_token"] = dbus.MakeVariant(selection.Token)
	}

	return opts
}

func (selection Selection) remember(ctx context.Context, granted options) bool {
	token, _ := granted["restore_token"].Value().(string)

	return selection.Save == nil || token == "" || selection.Save(ctx, token) == nil
}

func outputGrants(saved string) ([]string, bool) {
	list, multiple := strings.CutPrefix(saved, outputGrantsPrefix)
	if !multiple {
		if saved == "" {
			return nil, true
		}

		return []string{saved}, true
	}

	var tokens []string
	if json.Unmarshal([]byte(list), &tokens) != nil || len(tokens) < 2 || len(tokens) > maxOutputs || slices.Contains(tokens, "") {
		return nil, false
	}

	return tokens, true
}

func packOutputGrants(tokens []string) string {
	if len(tokens) == 1 {
		return tokens[0]
	}

	encoded, _ := json.Marshal(tokens)

	return outputGrantsPrefix + string(encoded)
}
