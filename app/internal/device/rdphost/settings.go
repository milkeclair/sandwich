package rdphost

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

func check(read lookup, running func() (bool, error)) error {
	if err := read.required(server, deny, 0, ErrDisabled); err != nil {
		return err
	}

	if err := read.required(listener, require, 1, ErrAuthentication); err != nil {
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
	if err != nil {
		return ErrUnavailable
	}

	if !active {
		return ErrStopped
	}

	return nil
}

// ポリシー更新の反映中でも、どちらかが禁止していれば開始しない。
func (read lookup) required(path, key string, want uint64, reason error) error {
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
