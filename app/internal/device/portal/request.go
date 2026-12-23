//go:build linux && !android && cgo

package portal

import (
	"context"
	"crypto/rand"
	"strings"

	"github.com/godbus/dbus/v5"
)

type call struct {
	method string
	opts   options
	args   []any
}

func (s *Session) request(ctx context.Context, request call) options {
	tag := "sandwich_" + rand.Text()
	request.opts["handle_token"] = dbus.MakeVariant(tag)
	owner := strings.ReplaceAll(strings.TrimPrefix(s.bus.Names()[0], ":"), ".", "_")
	expected := dbus.ObjectPath(root + "/request/" + owner + "/" + tag)

	var path dbus.ObjectPath
	if s.desktop.CallWithContext(ctx, request.method, 0, append(request.args, request.opts)...).Store(&path) != nil || path != expected {
		return nil
	}

	return s.response(ctx, path)
}

func (s *Session) response(ctx context.Context, path dbus.ObjectPath) options {
	for {
		select {
		case <-ctx.Done():
			s.bus.Object(service, path).Call("org.freedesktop.portal.Request.Close", dbus.FlagNoReplyExpected)

			return nil
		case signal := <-s.events:
			if signal == nil || signal.Name == "org.freedesktop.portal.Session.Closed" {
				return nil
			}

			if signal.Path != path || signal.Name != "org.freedesktop.portal.Request.Response" {
				continue
			}

			var status uint32

			var results options
			if dbus.Store(signal.Body, &status, &results) != nil || status != 0 {
				return nil
			}

			return results
		}
	}
}
