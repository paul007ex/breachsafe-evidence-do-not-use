// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

//go:build darwin || linux

package compose

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

func openSource(path string) (*os.File, os.FileInfo, error) {
	fd, err := unix.Open(
		path,
		unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOCTTY|unix.O_NOFOLLOW|unix.O_NONBLOCK,
		0,
	)
	if err != nil {
		if errors.Is(err, unix.ELOOP) {
			return nil, nil, errors.New("source symlink is not allowed")
		}
		return nil, nil, fmtOpenError(err)
	}
	file := os.NewFile(uintptr(fd), "admission-source")
	if file == nil {
		_ = unix.Close(fd)
		return nil, nil, errors.New("convert source descriptor")
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, nil, fmtOpenError(err)
	}
	if !info.Mode().IsRegular() {
		_ = file.Close()
		return nil, nil, errors.New("source is not a regular file")
	}
	if err := unix.SetNonblock(fd, false); err != nil {
		_ = file.Close()
		return nil, nil, fmtOpenError(err)
	}
	return file, info, nil
}

func fmtOpenError(err error) error {
	return fmt.Errorf("open admitted source: %w", err)
}
