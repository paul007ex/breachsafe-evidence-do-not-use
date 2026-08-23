// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

//go:build darwin || linux

package publish

import "golang.org/x/sys/unix"

var (
	errDestinationExists   = unix.EEXIST
	errDestinationNotEmpty = unix.ENOTEMPTY
	errCrossDevice         = unix.EXDEV
)
