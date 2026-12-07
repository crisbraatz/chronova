//go:build unix

package collection

import (
	"os"
	"syscall"
)

func openRegular(root *os.Root, name string) (*os.File, error) {
	// Avoid blocking when a regular file is replaced with a named pipe.
	return root.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK, 0)
}
