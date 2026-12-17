//go:build !windows

package input

type viewer struct{}

func newDevice() device         { return viewer{} }
func (viewer) confirm() bool    { return false }
func (viewer) safe() bool       { return false }
func (viewer) apply(Event) bool { return false }
func (viewer) release()         {}
