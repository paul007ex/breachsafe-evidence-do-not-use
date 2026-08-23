// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package cli owns the thin, versioned command-line contract.
package cli

import (
	"bytes"
	"context"
	"io"

	"github.com/paul007ex/breachsafe-evidence/internal/compose"
	"github.com/paul007ex/breachsafe-evidence/internal/version"
)

const (
	exitOK       = 0
	exitInternal = 1
	exitUsage    = 2
	exitDelivery = 74
	exitDeadline = 124
	exitCanceled = 130

	usage = `BreachSAFE Evidence composes exact, caller-supplied evidence artifacts.

Usage:
  breachsafe-evidence [help]
  breachsafe-evidence version
  breachsafe-evidence seal

Commands:
  help      Show this help text.
  version   Write machine-readable build and expected ePack identity as JSON.
  seal      Read one schema-v1 request from stdin and publish one verified Evidence Pack.
`
	usageError = "breachsafe-evidence: invalid command; run with help\n"
	writeError = "breachsafe-evidence: output write failed\n"
)

// Config contains only deployment-owned command configuration. The executable entry point derives
// the official core path from its installed bundle; request JSON never supplies it.
type Config struct {
	EpackCoreExecutable string
}

type sealOperation func(context.Context, compose.Request, compose.SealConfig) (compose.SealResult, error)

// Execute runs the command contract and returns a stable process exit code.
func Execute(
	ctx context.Context,
	config Config,
	args []string,
	stdin io.Reader,
	stdout io.Writer,
	stderr io.Writer,
) int {
	return execute(ctx, config, args, stdin, stdout, stderr, version.Current(), compose.Seal)
}

func execute(
	ctx context.Context,
	config Config,
	args []string,
	stdin io.Reader,
	stdout io.Writer,
	stderr io.Writer,
	build version.Info,
	seal sealOperation,
) int {
	switch {
	case len(args) == 0:
		return writeString(stdout, stderr, usage)
	case len(args) == 1 && isHelp(args[0]):
		return writeString(stdout, stderr, usage)
	case len(args) == 1 && isVersion(args[0]):
		var document bytes.Buffer
		if err := version.WriteJSON(&document); err != nil || writeExact(stdout, document.Bytes()) != nil {
			_, _ = io.WriteString(stderr, writeError)
			return exitInternal
		}
		return exitOK
	case len(args) == 1 && args[0] == "seal":
		return executeSeal(ctx, config, stdin, stdout, stderr, build, seal)
	default:
		if err := writeExact(stderr, []byte(usageError)); err != nil {
			return exitInternal
		}
		return exitUsage
	}
}

func isHelp(arg string) bool {
	return arg == "help" || arg == "-h" || arg == "--help"
}

func isVersion(arg string) bool {
	return arg == "version" || arg == "--version"
}

func writeString(stdout, stderr io.Writer, value string) int {
	if err := writeExact(stdout, []byte(value)); err != nil {
		_, _ = io.WriteString(stderr, writeError)
		return exitInternal
	}
	return exitOK
}

func writeExact(writer io.Writer, value []byte) error {
	if writer == nil {
		return io.ErrClosedPipe
	}
	for len(value) > 0 {
		written, err := writer.Write(value)
		if written < 0 || written > len(value) {
			return io.ErrShortWrite
		}
		value = value[written:]
		if err != nil {
			return err
		}
		if written == 0 {
			return io.ErrNoProgress
		}
	}
	return nil
}
