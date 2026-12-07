package organize

import (
	"golang.org/x/sys/unix"
	"os"
)

func renameExclusive(src *os.File, old string, dst *os.File, new string, opened *os.File) error {
	return unix.RenameatxNp(int(src.Fd()), old, int(dst.Fd()), new, unix.RENAME_EXCL)
}
