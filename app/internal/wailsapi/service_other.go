//go:build !linux || android

package wailsapi

import "context"

// OpenStandby は登録済みのOSユーザーの保管庫を使う。
func OpenStandby(_ context.Context, origin string) (*Devices, error) {
	return NewDevices(origin), nil
}
