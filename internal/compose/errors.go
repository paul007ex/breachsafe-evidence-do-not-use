// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package compose

import (
	"errors"
	"fmt"
)

// Code is a stable BreachSAFE classification for artifact admission.
type Code string

const (
	CodeInvalidRequest Code = "admission_invalid_request"
	CodeCanceled       Code = "admission_canceled"
	CodeDeadline       Code = "admission_deadline_exceeded"
	CodeSource         Code = "admission_source_rejected"
	CodeLimit          Code = "admission_limit_exceeded"
	CodeCopy           Code = "admission_copy_failed"
	CodeDigest         Code = "admission_digest_mismatch"
	CodeDestination    Code = "admission_destination_failed"
	CodeCleanup        Code = "admission_cleanup_failed"
)

// Error carries a stable code and optional fixed role without exposing a caller path.
type Error struct {
	Code  Code
	Role  Role
	cause error
}

func (e *Error) Error() string {
	if e.Role == "" {
		return fmt.Sprintf("artifact admission: %s", e.Code)
	}
	return fmt.Sprintf("artifact admission %s: %s", e.Role, e.Code)
}

// Unwrap preserves error identity without making the cause text part of the stable contract.
func (e *Error) Unwrap() error {
	return e.cause
}

// CodeOf returns the stable admission code carried by err, or an empty code otherwise.
func CodeOf(err error) Code {
	var admissionError *Error
	if errors.As(err, &admissionError) {
		return admissionError.Code
	}
	return ""
}

func newError(code Code, role Role, cause error) *Error {
	return &Error{Code: code, Role: role, cause: cause}
}
