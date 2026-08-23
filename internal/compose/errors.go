// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package compose

import (
	"errors"
	"fmt"
)

// Code is a stable BreachSAFE classification for artifact admission or attempt coordination.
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
	CodeSealInvalid    Code = "seal_invalid_request"
	CodeSealCanceled   Code = "seal_canceled"
	CodeSealDeadline   Code = "seal_deadline_exceeded"
	CodeWorkspace      Code = "seal_workspace_failed"
	CodeOutput         Code = "seal_output_rejected"
	CodeOutputLimit    Code = "seal_output_limit_exceeded"
	CodeSealCleanup    Code = "seal_cleanup_failed"
)

// Error carries a stable admission or seal code and optional fixed role without exposing a path.
type Error struct {
	Code  Code
	Role  Role
	cause error
}

func (e *Error) Error() string {
	switch e.Code {
	case CodeSealInvalid, CodeSealCanceled, CodeSealDeadline, CodeWorkspace, CodeOutput,
		CodeOutputLimit, CodeSealCleanup:
		return fmt.Sprintf("evidence pack seal: %s", e.Code)
	}
	if e.Role == "" {
		return fmt.Sprintf("artifact admission: %s", e.Code)
	}
	return fmt.Sprintf("artifact admission %s: %s", e.Role, e.Code)
}

// Unwrap preserves error identity without making the cause text part of the stable contract.
func (e *Error) Unwrap() error {
	return e.cause
}

// CodeOf returns the stable admission or seal code carried by err, or an empty code otherwise.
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
