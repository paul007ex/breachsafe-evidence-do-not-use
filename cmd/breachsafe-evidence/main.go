// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Command breachsafe-evidence is the BreachSAFE evidence compiler CLI.
package main

import (
	"context"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/paul007ex/breachsafe-evidence/internal/cli"
)

func main() {
	os.Exit(realMain())
}

func realMain() int {
	ignoreBrokenPipe()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	config := cli.Config{}
	if executable, err := os.Executable(); err == nil {
		config.EpackCoreExecutable, _ = resolveCoreExecutable(executable)
	}
	return run(ctx, config, os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
}

func ignoreBrokenPipe() {
	// Go otherwise restores SIGPIPE's default termination behavior for writes to stdout/stderr.
	// The CLI must observe EPIPE so it can report that publication committed but receipt delivery
	// failed instead of disappearing with an ambiguous signal exit.
	signal.Ignore(syscall.SIGPIPE)
}

func run(
	ctx context.Context,
	config cli.Config,
	args []string,
	stdin io.Reader,
	stdout io.Writer,
	stderr io.Writer,
) int {
	return cli.Execute(ctx, config, args, stdin, stdout, stderr)
}

func resolveCoreExecutable(executable string) (string, error) {
	resolved, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return "", err
	}
	abs, err := filepath.Abs(resolved)
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(abs), "epack-core"), nil
}
