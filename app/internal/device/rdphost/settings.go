package rdphost

import "errors"

const (
	defaultPort = 3389
	server      = `SYSTEM\CurrentControlSet\Control\Terminal Server`
	listener    = server + `\WinStations\RDP-Tcp`
	policy      = `SOFTWARE\Policies\Microsoft\Windows NT\Terminal Services`
	deny        = "fDenyTSConnections"
	require     = "UserAuthentication"
	port        = "PortNumber"
)

type lookup func(string, string) (uint64, bool, error)

// Validate はWindowsのローカル設定、グループポリシーとサービスの稼働状態を照合する。
func Validate(read lookup, running func() (bool, error)) error {
	if err := read.required(requirement{path: server, key: deny, want: 0, reason: ErrDisabled}); err != nil {
		return err
	}

	if err := read.required(requirement{path: listener, key: require, want: 1, reason: ErrAuthentication}); err != nil {
		return err
	}

	value, ok, err := read(listener, port)
	if err != nil || !ok {
		return ErrUnavailable
	}

	if value != defaultPort {
		return ErrPort
	}

	active, err := running()
	if progress, ok := errors.AsType[*Starting](err); ok {
		return progress
	}

	if err != nil {
		return ErrUnavailable
	}

	if !active {
		return ErrStopped
	}

	return nil
}

type requirement struct {
	path, key string
	want      uint64
	reason    error
}

// ポリシー更新の反映中でも、どちらかが禁止していれば開始しない。
func (read lookup) required(rule requirement) error {
	path, key, want, reason := rule.path, rule.key, rule.want, rule.reason

	local, ok, err := read(path, key)
	if err != nil || !ok {
		return ErrUnavailable
	}

	if local != want {
		return reason
	}

	enforced, present, err := read(policy, key)
	if err != nil {
		return ErrUnavailable
	}

	if present && enforced != want {
		return reason
	}

	return nil
}
