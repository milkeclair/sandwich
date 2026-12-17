//go:build !windows && ((!darwin && !linux) || !cgo || ios) && !android

package input

type viewer struct{}

func newDevice() device         { return viewer{} }
func (viewer) safe() bool       { return false }
func (viewer) apply(Event) bool { return false }
func (viewer) release()         {}

func (viewer) foreground() uint32 { return 0 }
