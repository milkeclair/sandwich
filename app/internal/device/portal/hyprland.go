//go:build linux && !android && cgo

package portal

import (
	"strings"

	"github.com/godbus/dbus/v5"
)

func hyprland(desktop string) bool {
	for name := range strings.SplitSeq(desktop, ":") {
		if strings.EqualFold(name, "Hyprland") {
			return true
		}
	}

	return false
}

// 仮想ポインターは画面全体を操作する。ウィンドウや領域のみの共有では許可しない。

func monitorNames(streams dbus.Variant) (map[uint32]string, bool) {
	var nodes []node
	if streams.Value() == nil || streams.Store(&nodes) != nil || len(nodes) == 0 {
		return nil, false
	}

	names := make(map[uint32]string)
	seen := make(map[string]bool, len(nodes))

	for _, nodeInfo := range nodes {
		if nodeInfo.Props["source_type"].Value() != uint32(1) {
			return nil, false
		}

		name, _ := nodeInfo.Props["mapping_id"].Value().(string)
		if strings.ContainsRune(name, 0) || name == "" && len(nodes) > 1 || seen[name] {
			return nil, false
		}

		names[nodeInfo.ID] = name
		seen[name] = true
	}

	return names, true
}

func (s *Session) Output(id uint32) (string, bool) {
	name, ok := s.source(id).outputs[id]

	return name, ok
}

func (s *Session) source(id uint32) *Session {
	for _, other := range s.extra {
		if _, ok := other.outputs[id]; ok {
			return other
		}
	}

	return s
}
