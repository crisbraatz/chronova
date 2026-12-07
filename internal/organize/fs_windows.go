package organize

import (
	"errors"
	"io/fs"
	"os"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Resolve a single filesystem component relative to its already-open parent.
// Reject every reparse point, including junctions.
func openChild(parent *os.File, name string, dir, mutation bool) (*os.File, error) {
	n, err := windows.NewNTUnicodeString(name)
	if err != nil {
		return nil, err
	}
	obj := windows.OBJECT_ATTRIBUTES{RootDirectory: windows.Handle(parent.Fd()), ObjectName: n, Attributes: windows.OBJ_CASE_INSENSITIVE}
	obj.Length = uint32(unsafe.Sizeof(obj))
	access := uint32(windows.FILE_GENERIC_READ)
	opts := uint32(windows.FILE_OPEN_REPARSE_POINT | windows.FILE_SYNCHRONOUS_IO_NONALERT)
	if dir {
		opts |= windows.FILE_DIRECTORY_FILE
		access |= windows.FILE_TRAVERSE
	} else {
		opts |= windows.FILE_NON_DIRECTORY_FILE
	}
	if mutation {
		access |= windows.DELETE
	}
	var h windows.Handle
	err = windows.NtCreateFile(&h, access, &obj, &windows.IO_STATUS_BLOCK{}, nil, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, windows.FILE_OPEN, opts, 0, 0)
	if err != nil {
		return nil, err
	}
	var st windows.ByHandleFileInformation
	if err = windows.GetFileInformationByHandle(h, &st); err != nil || st.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		windows.CloseHandle(h)
		if err != nil {
			return nil, err
		}
		return nil, errors.New("refusing a reparse point")
	}
	return os.NewFile(uintptr(h), name), nil
}
func renameExclusive(src *os.File, old string, dst *os.File, new string, opened *os.File) error {
	name, err := windows.UTF16FromString(new)
	if err != nil {
		return err
	}
	const maxNameUnits = 255
	if len(name)-1 > maxNameUnits {
		return windows.ERROR_FILENAME_EXCED_RANGE
	}

	// FILE_RENAME_INFORMATION requires the fixed structure size plus the
	// filename bytes, even for short names. Leave room for its trailing padding.
	var info struct {
		ReplaceIfExists uint32
		RootDirectory   windows.Handle
		FileNameLength  uint32
		FileName        [maxNameUnits + 3]uint16
	}
	info.RootDirectory = windows.Handle(dst.Fd())
	info.FileNameLength = uint32((len(name) - 1) * 2)
	copy(info.FileName[:], name)
	err = windows.NtSetInformationFile(windows.Handle(opened.Fd()), &windows.IO_STATUS_BLOCK{}, (*byte)(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info)), windows.FileRenameInformation)
	runtime.KeepAlive(dst)
	if errors.Is(err, windows.STATUS_OBJECT_NAME_COLLISION) {
		return fs.ErrExist
	}
	return err
}
func unlink(parent *os.File, name string, dir bool, opened *os.File) error {
	// Use the verified object handle rather than re-resolving the name.
	remove := byte(1)
	return windows.NtSetInformationFile(windows.Handle(opened.Fd()), &windows.IO_STATUS_BLOCK{}, &remove, 1, windows.FileDispositionInformation)
}
func isNonempty(err error) bool {
	return errors.Is(err, windows.STATUS_DIRECTORY_NOT_EMPTY) || errors.Is(err, windows.ERROR_DIR_NOT_EMPTY)
}
