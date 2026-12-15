//go:build !windows || go1.23

package fileio

import "os"

func createExclusive(name string, mode os.FileMode) (*os.File, error) {
	return os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_EXCL, mode)
}
