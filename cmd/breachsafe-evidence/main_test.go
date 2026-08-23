// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/paul007ex/breachsafe-evidence/internal/cli"
)

func TestRunDelegatesToCLI(t *testing.T) {
	t.Parallel()

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := run(context.Background(), cli.Config{}, []string{"help"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("run() exit = %d, want 0", code)
	}
	if !strings.Contains(stdout.String(), "breachsafe-evidence version") {
		t.Fatalf("stdout = %q, want command help", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestResolveCoreExecutableUsesRealSibling(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()
	bundle := filepath.Join(directory, "bundle")
	links := filepath.Join(directory, "links")
	if err := os.Mkdir(bundle, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(links, 0o700); err != nil {
		t.Fatal(err)
	}
	executable := filepath.Join(bundle, "breachsafe-evidence")
	if err := os.WriteFile(executable, []byte("probe"), 0o400); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(links, "breachsafe-evidence")
	if err := os.Symlink(executable, link); err != nil {
		t.Fatal(err)
	}

	resolvedExecutable, err := filepath.EvalSymlinks(executable)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(filepath.Dir(resolvedExecutable), "epack-core")
	for _, input := range []string{executable, link} {
		got, err := resolveCoreExecutable(input)
		if err != nil {
			t.Fatalf("resolveCoreExecutable(%q) error = %v", input, err)
		}
		if got != want {
			t.Fatalf("resolveCoreExecutable(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestResolveCoreExecutableRejectsMissingPath(t *testing.T) {
	t.Parallel()

	if got, err := resolveCoreExecutable(filepath.Join(t.TempDir(), "missing")); err == nil || got != "" {
		t.Fatalf("resolveCoreExecutable() = %q, %v, want empty error result", got, err)
	}
}

func TestIgnoreBrokenPipeMakesWriteFailureObservable(t *testing.T) {
	if os.Getenv("BREACHSAFE_TEST_BROKEN_PIPE") == "1" {
		ignoreBrokenPipe()
		var ready [1]byte
		if _, err := io.ReadFull(os.Stdin, ready[:]); err != nil {
			os.Exit(70)
		}
		if _, err := os.Stdout.Write([]byte("published receipt")); err == nil {
			os.Exit(71)
		}
		os.Exit(74)
	}

	// #nosec G204,G702 -- the current signed test binary and a fixed argument are intentional.
	command := exec.Command(os.Args[0], "-test.run=^TestIgnoreBrokenPipeMakesWriteFailureObservable$")
	command.Env = append(os.Environ(), "BREACHSAFE_TEST_BROKEN_PIPE=1")
	stdin, err := command.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := command.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	command.Stderr = &stderr
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	if err := stdout.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := stdin.Write([]byte{'x'}); err != nil {
		t.Fatal(err)
	}
	if err := stdin.Close(); err != nil {
		t.Fatal(err)
	}
	waitErr := command.Wait()
	var exitError *exec.ExitError
	if !errors.As(waitErr, &exitError) || exitError.ExitCode() != 74 {
		t.Fatalf("helper exit = %v, want observable write-error exit 74; stderr = %q", waitErr, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("helper stderr = %q, want empty", stderr.String())
	}
}
