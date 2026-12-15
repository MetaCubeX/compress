//go:build !go1.23

package fileio

import (
	"os"
	"syscall"
)

// Before Go 1.23, O_EXCL on Windows followed dangling symlinks.
// Open the reparse point itself so CREATE_NEW rejects an existing link.
func createExclusive(name string, mode os.FileMode) (*os.File, error) {
	path, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: name, Err: err}
	}
	attrs := uint32(syscall.FILE_ATTRIBUTE_NORMAL)
	if mode&0o200 == 0 {
		attrs = syscall.FILE_ATTRIBUTE_READONLY
	}
	h, err := syscall.CreateFile(path, syscall.GENERIC_WRITE, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil,
		syscall.CREATE_NEW, attrs|syscall.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: name, Err: err}
	}
	return os.NewFile(uintptr(h), name), nil
}
