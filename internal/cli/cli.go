// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package cli owns the thin, versioned command-line contract.
package cli

import (
	"io"

	"github.com/paul007ex/breachsafe-evidence/internal/version"
)

const (
	exitOK       = 0
	exitInternal = 1
	exitUsage    = 2

	usage = `BreachSAFE Evidence composes exact, caller-supplied evidence artifacts.

Usage:
  breachsafe-evidence [help]
  breachsafe-evidence version

Commands:
  help      Show this help text.
  version   Write machine-readable build and expected ePack identity as JSON.
`
	usageError = "breachsafe-evidence: invalid command; run with help\n"
	writeError = "breachsafe-evidence: output write failed\n"
)

// Execute runs the foundation command contract and returns a process exit code.
func Execute(args []string, stdout, stderr io.Writer) int {
	switch {
	case len(args) == 0:
		return writeString(stdout, stderr, usage)
	case len(args) == 1 && isHelp(args[0]):
		return writeString(stdout, stderr, usage)
	case len(args) == 1 && isVersion(args[0]):
		if err := version.WriteJSON(stdout); err != nil {
			_, _ = io.WriteString(stderr, writeError)
			return exitInternal
		}
		return exitOK
	default:
		if _, err := io.WriteString(stderr, usageError); err != nil {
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
	if _, err := io.WriteString(stdout, value); err != nil {
		_, _ = io.WriteString(stderr, writeError)
		return exitInternal
	}
	return exitOK
}
