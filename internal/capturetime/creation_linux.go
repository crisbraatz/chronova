package capturetime

import (
	"errors"
	"io/fs"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

func creationTime(file *os.File, _ fs.FileInfo) (time.Time, error) {
	handle, err := file.SyscallConn()
	if err != nil {
		return time.Time{}, err
	}

	var stat unix.Statx_t
	var statError error
	err = handle.Control(func(descriptor uintptr) {
		statError = unix.Statx(int(descriptor), "", unix.AT_EMPTY_PATH, unix.STATX_BTIME, &stat)
	})
	if err != nil {
		return time.Time{}, err
	}
	if errors.Is(statError, unix.ENOSYS) || errors.Is(statError, unix.EOPNOTSUPP) ||
		errors.Is(statError, unix.EINVAL) || errors.Is(statError, unix.EPERM) {
		return time.Time{}, nil
	}
	if statError != nil {
		return time.Time{}, statError
	}
	if stat.Mask&unix.STATX_BTIME == 0 {
		return time.Time{}, nil
	}
	return time.Unix(stat.Btime.Sec, int64(stat.Btime.Nsec)).UTC(), nil
}
