//go:build windows

package rdphost

import (
	"context"
	"net"
	"strconv"

	"golang.org/x/sys/windows"
)

// Dial は証明書の照合名と接続済みの標準RDPを返す。照合名は接続先の解決に使わない。
func Dial(ctx context.Context) (net.Conn, string, error) {
	return dial(ctx, true)
}

// DialSession は現地から明示的に開始した標準RDP受付に対して接続する。
func DialSession(ctx context.Context) (net.Conn, string, error) {
	return dial(ctx, false)
}

func dial(ctx context.Context, preLogin bool) (net.Conn, string, error) {
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}

	if err := Check(); err != nil {
		return nil, "", err
	}

	if preLogin {
		if err := Console(); err != nil {
			return nil, "", err
		}
	}

	host, err := computerName()
	if err != nil {
		return nil, "", err
	}

	var dialer net.Dialer

	conn, err := dialer.DialContext(ctx, "tcp4", endpoint())
	if err != nil {
		return nil, "", err
	}

	return conn, host, nil
}

func endpoint() string {
	return net.JoinHostPort("127.0.0.1", strconv.Itoa(defaultPort))
}

func computerName() (string, error) {
	const capacity = 256
	var name [capacity]uint16
	size := uint32(len(name))

	err := windows.GetComputerNameEx(windows.ComputerNameDnsFullyQualified, &name[0], &size)
	if err != nil || size == 0 || size >= capacity {
		return "", ErrUnavailable
	}

	return windows.UTF16ToString(name[:size]), nil
}
