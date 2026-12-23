//go:build !linux || android

package wailsapi

import "context"

// standbyDevices は登録済みのOSユーザーの保管庫を使う。
func standbyDevices(_ context.Context, origin string) (*Devices, error) {
	return NewDevices(origin), nil
}
