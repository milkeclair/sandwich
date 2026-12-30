//go:build linux && !android && cgo

package portal

import "context"

type share struct {
	selection Selection
	service   string
}

func (s *Session) share(ctx context.Context, source share) string {
	opts := source.selection.sources()

	embedded := s.embedCursor(ctx, opts)
	if s.request(ctx, call{method: cast + "SelectSources", opts: opts, args: []any{s.handle}}) == nil {
		return noSources
	}

	granted := s.request(ctx, call{method: source.service + "Start", opts: options{}, args: []any{s.handle, ""}})
	if granted == nil {
		return noGrant
	}

	if reason := s.configure(granted, source.service == cast); reason != "" {
		return reason
	}

	for index := range s.layout {
		s.layout[index].Portal.EmbeddedCursor = embedded
	}

	if !source.selection.remember(ctx, granted) {
		return noRestore
	}

	return ""
}

func (s *Session) configure(granted options, virtual bool) string {
	if !virtual && granted["devices"].Value() != keyboardPointer {
		return noDevices
	}

	if virtual {
		names, ok := monitorNames(granted["streams"])
		if !ok {
			return noOutput
		}

		s.outputs = names
	}

	s.layout = displays(granted["streams"])
	if len(s.layout) == 0 {
		return noSize
	}

	return ""
}
