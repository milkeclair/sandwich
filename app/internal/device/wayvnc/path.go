//go:build linux && !android

package wayvnc

import (
	"os"
	"path/filepath"
	"strconv"

	"golang.org/x/sys/unix"
)

func (s *Socket) address() string {
	return "/proc/self/fd/" + strconv.FormatUint(uint64(s.file.Fd()), 10)
}

func socketPath() (string, error) {
	dir := os.Getenv("XDG_RUNTIME_DIR")

	uid := os.Geteuid()
	if uid == 0 || !filepath.IsAbs(dir) {
		return "", os.ErrPermission
	}

	var stat unix.Stat_t
	if err := unix.Lstat(dir, &stat); err != nil {
		return "", err
	}

	if stat.Mode&unix.S_IFMT != unix.S_IFDIR || stat.Mode&0o777 != 0o700 || int64(stat.Uid) != int64(uid) {
		return "", os.ErrPermission
	}

	path := filepath.Join(dir, "sandwich-wayvnc.sock")
	if err := unix.Lstat(path, &stat); err != nil {
		return "", err
	}

	if stat.Mode&unix.S_IFMT != unix.S_IFSOCK || int64(stat.Uid) != int64(uid) {
		return "", os.ErrPermission
	}

	return path, nil
}
