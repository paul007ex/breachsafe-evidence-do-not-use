// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

//go:build !darwin && !linux

package compose

import (
	"errors"
	"os"
)

func openSource(string) (*os.File, os.FileInfo, error) {
	return nil, nil, errors.New("artifact admission is unsupported on this platform")
}
