// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

//go:build darwin || linux

package publish

import (
	"errors"
	"testing"

	"golang.org/x/sys/unix"
)

func TestClassifyRename(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		err  error
		code Code
	}{
		{err: unix.EEXIST, code: CodeCollision},
		{err: unix.ENOTEMPTY, code: CodeCollision},
		{err: unix.EXDEV, code: CodeCrossDevice},
		{err: errUnsupported, code: CodeUnsupported},
		{err: unix.EIO, code: CodeFailed},
	} {
		err := classifyRename(test.err)
		if CodeOf(err) != test.code || !errors.Is(err, test.err) {
			t.Fatalf("classifyRename(%v) = %v, want %s with identity", test.err, err, test.code)
		}
	}
}
