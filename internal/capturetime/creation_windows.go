package capturetime

import (
	"io/fs"
	"os"
	"syscall"
	"time"
)

func creationTime(_ *os.File, info fs.FileInfo) (time.Time, error) {
	stat, ok := info.Sys().(*syscall.Win32FileAttributeData)
	if !ok || stat.CreationTime == (syscall.Filetime{}) {
		return time.Time{}, nil
	}
	return time.Unix(0, stat.CreationTime.Nanoseconds()).UTC(), nil
}
