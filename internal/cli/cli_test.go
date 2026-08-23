// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/paul007ex/breachsafe-evidence/internal/version"
)

func TestExecuteHelp(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{nil, {"help"}, {"-h"}, {"--help"}} {
		args := args
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			t.Parallel()

			var stdout bytes.Buffer
			var stderr bytes.Buffer
			if code := executeForTest(args, &stdout, &stderr); code != exitOK {
				t.Fatalf("Execute() exit = %d, want %d", code, exitOK)
			}
			if stdout.String() != usage {
				t.Fatalf("stdout = %q, want usage", stdout.String())
			}
			if stderr.Len() != 0 {
				t.Fatalf("stderr = %q, want empty", stderr.String())
			}
		})
	}
}

func TestExecuteVersion(t *testing.T) {
	t.Parallel()

	for _, arg := range []string{"version", "--version"} {
		arg := arg
		t.Run(arg, func(t *testing.T) {
			t.Parallel()

			var stdout bytes.Buffer
			var stderr bytes.Buffer
			if code := executeForTest([]string{arg}, &stdout, &stderr); code != exitOK {
				t.Fatalf("Execute() exit = %d, want %d", code, exitOK)
			}
			var got version.Info
			if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
				t.Fatalf("version output is not JSON: %v", err)
			}
			if got != version.Current() {
				t.Fatalf("version output = %#v, want %#v", got, version.Current())
			}
			if stderr.Len() != 0 {
				t.Fatalf("stderr = %q, want empty", stderr.String())
			}
		})
	}
}

func TestExecuteRejectsUnknownAndExtraArguments(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{{"unknown"}, {"version", "extra"}, {"--", "version"}} {
		args := args
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			t.Parallel()

			var stdout bytes.Buffer
			var stderr bytes.Buffer
			if code := executeForTest(args, &stdout, &stderr); code != exitUsage {
				t.Fatalf("Execute() exit = %d, want %d", code, exitUsage)
			}
			if stdout.Len() != 0 {
				t.Fatalf("stdout = %q, want empty", stdout.String())
			}
			if stderr.String() != usageError {
				t.Fatalf("stderr = %q, want %q", stderr.String(), usageError)
			}
		})
	}
}

func TestExecuteBoundsUnknownArgumentDiagnostic(t *testing.T) {
	t.Parallel()

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	arg := strings.Repeat("x", 1<<20)
	if code := executeForTest([]string{arg}, &stdout, &stderr); code != exitUsage {
		t.Fatalf("Execute() exit = %d, want %d", code, exitUsage)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout length = %d, want 0", stdout.Len())
	}
	if stderr.Len() != len(usageError) {
		t.Fatalf("stderr length = %d, want %d", stderr.Len(), len(usageError))
	}
}

func TestExecuteClassifiesOutputFailure(t *testing.T) {
	t.Parallel()

	var stderr bytes.Buffer
	if code := executeForTest(nil, failingWriter{}, &stderr); code != exitInternal {
		t.Fatalf("Execute() exit = %d, want %d", code, exitInternal)
	}
	if stderr.String() != writeError {
		t.Fatalf("stderr = %q, want %q", stderr.String(), writeError)
	}
}

func TestExecuteClassifiesVersionOutputFailure(t *testing.T) {
	t.Parallel()

	var stderr bytes.Buffer
	if code := executeForTest([]string{"version"}, failingWriter{}, &stderr); code != exitInternal {
		t.Fatalf("Execute() exit = %d, want %d", code, exitInternal)
	}
	if stderr.String() != writeError {
		t.Fatalf("stderr = %q, want %q", stderr.String(), writeError)
	}
}

func TestExecuteClassifiesDiagnosticFailure(t *testing.T) {
	t.Parallel()

	var stdout bytes.Buffer
	if code := executeForTest([]string{"unknown"}, &stdout, failingWriter{}); code != exitInternal {
		t.Fatalf("Execute() exit = %d, want %d", code, exitInternal)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
}

func FuzzExecute(f *testing.F) {
	for _, seed := range []string{"", "help", "version", "--version", "seal", "--", "-x", "\x00"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, arg string) {
		var stdout bytes.Buffer
		var stderr bytes.Buffer
		code := executeForTest([]string{arg}, &stdout, &stderr)
		if code != exitOK && code != exitUsage {
			t.Fatalf("Execute() exit = %d, want %d or %d", code, exitOK, exitUsage)
		}
		if stdout.Len()+stderr.Len() > len(usage)+2048 {
			t.Fatalf("combined output length = %d, want bounded output", stdout.Len()+stderr.Len())
		}
	})
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("test writer failure")
}

func executeForTest(args []string, stdout, stderr io.Writer) int {
	return Execute(context.Background(), Config{}, args, strings.NewReader(""), stdout, stderr)
}
