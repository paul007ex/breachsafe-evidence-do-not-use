// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package epackcli

import (
	"errors"
	"fmt"
)

// Code is a stable BreachSAFE classification for the contained ePack process boundary.
type Code string

const (
	CodeInvalidConfig Code = "epack_invalid_config"
	CodeIdentity      Code = "epack_identity_mismatch"
	CodeStart         Code = "epack_start_failed"
	CodeCanceled      Code = "epack_canceled"
	CodeDeadline      Code = "epack_deadline_exceeded"
	CodeOutputLimit   Code = "epack_output_limit"
	CodeBuild         Code = "epack_build_failed"
	CodeVerify        Code = "epack_verify_failed"
	CodeProtocol      Code = "epack_protocol_error"
)

// Operation identifies the fixed upstream operation that failed.
type Operation string

const (
	operationConfigure Operation = "configure"
	operationVersion   Operation = "version"
	operationBuild     Operation = "build"
	operationVerify    Operation = "verify"
)

// Diagnostics contains bounded, redacted child output. It is diagnostic evidence, not a
// machine-readable result and must never be used for branching.
type Diagnostics struct {
	Stdout          string
	Stderr          string
	StdoutTruncated bool
	StderrTruncated bool
}

// Error is the stable error contract for the ePack process boundary.
type Error struct {
	Code        Code
	Operation   Operation
	ExitCode    int
	Diagnostics Diagnostics
	cause       error
}

func (e *Error) Error() string {
	return fmt.Sprintf("epack %s: %s", e.Operation, e.Code)
}

// Unwrap preserves the causal error without making its message part of the stable contract.
func (e *Error) Unwrap() error {
	return e.cause
}

// CodeOf returns the stable code carried by err, or the empty code for a non-epackcli error.
func CodeOf(err error) Code {
	var processError *Error
	if errors.As(err, &processError) {
		return processError.Code
	}
	return ""
}

func newError(code Code, operation Operation, cause error) *Error {
	return &Error{Code: code, Operation: operation, ExitCode: -1, cause: cause}
}

func errorWithDiagnostics(code Code, operation Operation, cause error, diagnostics Diagnostics) *Error {
	err := newError(code, operation, cause)
	err.Diagnostics = diagnostics
	return err
}
