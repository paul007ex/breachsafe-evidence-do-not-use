// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package publish

import (
	"errors"
	"fmt"
)

// Code is a stable BreachSAFE classification for Evidence Pack publication.
type Code string

const (
	CodeInvalidPath Code = "publish_invalid_path"
	CodeSource      Code = "publish_source_rejected"
	CodeCollision   Code = "publish_destination_exists"
	CodeCrossDevice Code = "publish_cross_device"
	CodeUnsupported Code = "publish_unsupported"
	CodeFailed      Code = "publish_failed"
)

var errUnsupported = errors.New("atomic no-replace publication is unsupported")

// Error carries a stable code without exposing either publication path.
type Error struct {
	Code  Code
	cause error
}

func (e *Error) Error() string {
	return fmt.Sprintf("evidence pack publication: %s", e.Code)
}

// Unwrap preserves safe filesystem error identity without adding a path to the public message.
func (e *Error) Unwrap() error {
	return e.cause
}

// CodeOf returns the stable publication code carried by err, or an empty code otherwise.
func CodeOf(err error) Code {
	var publishError *Error
	if errors.As(err, &publishError) {
		return publishError.Code
	}
	return ""
}

func newError(code Code, cause error) *Error {
	return &Error{Code: code, cause: cause}
}
