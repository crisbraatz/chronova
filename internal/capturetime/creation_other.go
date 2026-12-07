//go:build !darwin && !linux && !windows

package capturetime

import (
	"io/fs"
	"os"
	"time"
)

func creationTime(_ *os.File, _ fs.FileInfo) (time.Time, error) {
	return time.Time{}, nil
}
