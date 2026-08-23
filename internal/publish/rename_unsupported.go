// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

//go:build !darwin && !linux

package publish

import "errors"

var (
	errDestinationExists   = errors.New("destination exists")
	errDestinationNotEmpty = errors.New("destination is not empty")
	errCrossDevice         = errors.New("cross-device rename")
)

func renameNoReplace(string, string) error {
	return errUnsupported
}
