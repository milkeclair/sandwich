//go:build !linux || android || !cgo

package input

import "runtime"

// CanGrant はWindowsの通常デスクトップで復旧の許可を設定できるか確認する。
func CanGrant() bool {
	return runtime.GOOS == "windows" && CanApprove()
}
