// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

//go:build linux

package publish

import "golang.org/x/sys/unix"

func renameNoReplace(staging, destination string) error {
	return unix.Renameat2(
		unix.AT_FDCWD,
		staging,
		unix.AT_FDCWD,
		destination,
		unix.RENAME_NOREPLACE,
	)
}
