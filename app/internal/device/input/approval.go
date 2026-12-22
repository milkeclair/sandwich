//go:build android || (!windows && !(darwin && !ios && cgo) && !(linux && cgo))

package input

// CanApprove はデスクトップ向けの受付を提供しない環境では使えない。
func CanApprove() bool { return false }
