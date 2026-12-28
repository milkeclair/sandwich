//go:build linux && !android && cgo

package portal

import (
	"context"
	"encoding/json"
	"os/exec"
	"slices"
	"strings"
	"time"
)

const (
	maxOutputs         = 64
	outputGrantsPrefix = "screens:"
)

func (s *Session) shareOutputs(ctx context.Context, selection Selection) string {
	tokens, valid := outputGrants(selection.Token)
	if !valid {
		return noRestore
	}

	if len(tokens) == 0 {
		tokens = make([]string, monitorCount(ctx))
	}

	var updated []string

	first, failure := s.shareOutput(ctx, tokens[0], selection.Save != nil)
	if failure != "" {
		return failure
	}

	if first != "" {
		updated = append(updated, first)
	}

	// 個別の出力を識別できないポータルからは、追加の入力先を作らない。
	if len(tokens) > len(s.layout) && s.namedOutputs() {
		deadline, _ := ctx.Deadline()
		extras, cancel := context.WithDeadline(ctx, deadline.Add(-time.Second))
		updated = s.shareAdditional(extras, outputSelection{tokens: tokens[len(s.layout):], remember: selection.Save != nil, updated: updated})
		cancel()
	}

	if len(updated) > 0 && selection.Save(ctx, packOutputGrants(updated)) != nil {
		return noRestore
	}

	return ""
}

func (s *Session) shareOutput(ctx context.Context, token string, remember bool) (string, string) {
	var next string

	selection := Selection{Token: token}
	if remember {
		selection.Save = func(_ context.Context, issued string) error {
			next = issued

			return nil
		}
	}

	failure := s.share(ctx, share{selection: selection, service: cast})

	return next, failure
}

type outputSelection struct {
	tokens   []string
	remember bool
	updated  []string
}

func (s *Session) shareAdditional(ctx context.Context, selection outputSelection) []string {
	tokens, remember, updated := selection.tokens, selection.remember, selection.updated
	for _, token := range tokens {
		if ctx.Err() != nil || len(s.screens()) >= maxOutputs {
			break
		}

		other, failure := connect(ctx)
		if failure != "" {
			break
		}

		if other.create(ctx, cast) != "" {
			other.Close()
			break
		}

		next, failure := other.shareOutput(ctx, token, remember)
		if failure != "" {
			other.Close()
			break
		}

		if !s.include(other) {
			other.Close()
			continue
		}

		if next != "" {
			updated = append(updated, next)
		}
	}

	return updated
}

func (s *Session) namedOutputs() bool {
	for _, display := range s.layout {
		if s.outputs[display.ID] == "" {
			return false
		}
	}

	return len(s.layout) > 0
}

func (s *Session) include(other *Session) bool {
	current := s.screens()
	if !other.namedOutputs() || len(current)+len(other.layout) > maxOutputs {
		return false
	}

	names := make(map[string]bool, len(current)+len(other.layout))

	ids := make(map[uint32]bool, len(current))
	for _, display := range current {
		name, _ := s.Output(display.ID)
		names[name] = true
		ids[display.ID] = true
	}

	for _, display := range other.layout {
		name := other.outputs[display.ID]
		if ids[display.ID] || names[name] {
			return false
		}

		names[name] = true
	}

	s.all = slices.Concat(current, other.layout)
	s.extra = append(s.extra, other)

	return true
}

func monitorCount(ctx context.Context) int {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()

	raw, err := exec.CommandContext(ctx, "hyprctl", "-j", "monitors").Output()
	if err != nil {
		return 1
	}

	var outputs []struct {
		Name     string `json:"name"`
		MirrorOf string `json:"mirrorOf"`
	}
	if json.Unmarshal(raw, &outputs) != nil {
		return 1
	}

	count := 0

	for _, output := range outputs {
		if output.Name != "" && (output.MirrorOf == "" || output.MirrorOf == "none") {
			count++
		}
	}

	return min(max(count, 1), maxOutputs)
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
