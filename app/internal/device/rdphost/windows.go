//go:build windows

package rdphost

import (
	"errors"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Check はこのPCの設定だけを調べる。通信先の証明書は操作側で照合する。
func Check() error { return Validate(setting, running) }

func setting(path, name string) (uint64, bool, error) {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if errors.Is(err, registry.ErrNotExist) {
		return 0, false, nil
	}

	if err != nil {
		return 0, false, err
	}

	defer func() { _ = key.Close() }()

	value, kind, err := key.GetIntegerValue(name)
	if errors.Is(err, registry.ErrNotExist) {
		return 0, false, nil
	}

	if err != nil || kind != registry.DWORD {
		return 0, false, ErrUnavailable
	}

	return value, true, nil
}

func running() (bool, error) {
	manager, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return false, err
	}

	defer func() { _ = windows.CloseServiceHandle(manager) }()

	name, err := windows.UTF16PtrFromString("TermService")
	if err != nil {
		return false, err
	}

	service, err := windows.OpenService(manager, name, windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return false, err
	}

	defer func() { _ = windows.CloseServiceHandle(service) }()

	var status windows.SERVICE_STATUS
	if err = windows.QueryServiceStatus(service, &status); err != nil {
		return false, err
	}

	return serviceState(status)
}

func serviceState(status windows.SERVICE_STATUS) (bool, error) {
	if status.CurrentState == windows.SERVICE_START_PENDING {
		return false, &Starting{Checkpoint: status.CheckPoint, WaitHint: time.Duration(status.WaitHint) * time.Millisecond}
	}

	return status.CurrentState == windows.SERVICE_RUNNING, nil
}
