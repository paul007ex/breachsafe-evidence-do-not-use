// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package publish

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func TestPublishMovesNewFile(t *testing.T) {
	t.Parallel()

	directory := privateDirectory(t)
	staging := filepath.Join(directory, "staging")
	destination := filepath.Join(directory, "published")
	want := []byte("sealed")
	mustWrite(t, staging, want, 0o600)

	if err := Publish(staging, destination); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}
	assertAbsent(t, staging)
	if got := mustRead(t, destination); !reflect.DeepEqual(got, want) {
		t.Fatalf("destination = %q, want %q", got, want)
	}
	info, err := os.Stat(destination)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("destination mode = %v, %v; want 0600", info, err)
	}
}

func TestValidateDestinationChecksSyntaxWithoutPrecheckingFilesystem(t *testing.T) {
	t.Parallel()

	directory := privateDirectory(t)
	missing := filepath.Join(directory, "missing.epack")
	if err := ValidateDestination(missing); err != nil {
		t.Fatalf("ValidateDestination(missing) error = %v", err)
	}
	existing := filepath.Join(directory, "existing.epack")
	mustWrite(t, existing, []byte("existing"), 0o600)
	if err := ValidateDestination(existing); err != nil {
		t.Fatalf("ValidateDestination(existing) error = %v", err)
	}
	root := filepath.VolumeName(directory) + string(filepath.Separator)
	if err := ValidateDestination(root); CodeOf(err) != CodeInvalidPath {
		t.Fatalf("ValidateDestination(root) error = %v, want %s", err, CodeInvalidPath)
	}
}

func TestPublishDoesNotReplaceExistingPaths(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		prepare func(*testing.T, string, string)
		assert  func(*testing.T, string, string)
	}{
		{
			name: "regular file",
			prepare: func(t *testing.T, destination, _ string) {
				mustWrite(t, destination, []byte("old"), 0o600)
			},
			assert: func(t *testing.T, destination, _ string) {
				if got := mustRead(t, destination); string(got) != "old" {
					t.Fatalf("destination = %q, want old", got)
				}
			},
		},
		{
			name: "symlink",
			prepare: func(t *testing.T, destination, target string) {
				mustWrite(t, target, []byte("old"), 0o600)
				if err := os.Symlink(target, destination); err != nil {
					t.Fatal(err)
				}
			},
			assert: func(t *testing.T, destination, target string) {
				info, err := os.Lstat(destination)
				if err != nil || info.Mode()&os.ModeSymlink == 0 {
					t.Fatalf("destination symlink was not preserved: %v", err)
				}
				if got := mustRead(t, target); string(got) != "old" {
					t.Fatalf("target = %q, want old", got)
				}
			},
		},
		{
			name: "directory",
			prepare: func(t *testing.T, destination, _ string) {
				if err := os.Mkdir(destination, 0o700); err != nil {
					t.Fatal(err)
				}
			},
			assert: func(t *testing.T, destination, _ string) {
				info, err := os.Lstat(destination)
				if err != nil || !info.IsDir() {
					t.Fatalf("destination directory was not preserved: %v", err)
				}
			},
		},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			directory := privateDirectory(t)
			staging := filepath.Join(directory, "staging")
			destination := filepath.Join(directory, "published")
			target := filepath.Join(directory, "target")
			mustWrite(t, staging, []byte("new"), 0o600)
			test.prepare(t, destination, target)

			err := Publish(staging, destination)
			if CodeOf(err) != CodeCollision || !errors.Is(err, os.ErrExist) {
				t.Fatalf("Publish() error = %v, want collision wrapping exist", err)
			}
			if got := mustRead(t, staging); string(got) != "new" {
				t.Fatalf("staging = %q, want new", got)
			}
			test.assert(t, destination, target)
		})
	}
}

func TestPublishDestinationFailurePreservesStaging(t *testing.T) {
	t.Parallel()

	directory := privateDirectory(t)
	staging := filepath.Join(directory, "staging")
	destination := filepath.Join(directory, "missing-parent", "published")
	mustWrite(t, staging, []byte("pack"), 0o600)

	err := Publish(staging, destination)
	if CodeOf(err) != CodeFailed || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Publish() error = %v, want failed wrapping not-exist", err)
	}
	if strings.Contains(err.Error(), destination) ||
		strings.Contains(errors.Unwrap(err).Error(), destination) {
		t.Fatalf("Publish() exposed destination path: %v", err)
	}
	if got := mustRead(t, staging); string(got) != "pack" {
		t.Fatalf("staging = %q, want pack", got)
	}
	assertAbsent(t, destination)
}

func TestConcurrentPublishHasExactlyOneWinner(t *testing.T) {
	t.Parallel()

	const contenders = 32
	directory := privateDirectory(t)
	destination := filepath.Join(directory, "published")
	start := make(chan struct{})
	errorsByPublisher := make(chan error, contenders)
	var wait sync.WaitGroup

	for index := range contenders {
		staging := filepath.Join(directory, fmt.Sprintf("staging-%02d", index))
		mustWrite(t, staging, []byte(fmt.Sprintf("payload-%02d", index)), 0o600)
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			errorsByPublisher <- Publish(staging, destination)
		}()
	}

	close(start)
	wait.Wait()
	close(errorsByPublisher)

	successes := 0
	collisions := 0
	for err := range errorsByPublisher {
		switch CodeOf(err) {
		case "":
			successes++
		case CodeCollision:
			collisions++
		default:
			t.Fatalf("unexpected publish error: %v", err)
		}
	}
	if successes != 1 || collisions != contenders-1 {
		t.Fatalf("successes = %d, collisions = %d", successes, collisions)
	}
	if got := mustRead(t, destination); len(got) != len("payload-00") {
		t.Fatalf("published payload = %q", got)
	}
	remaining, err := filepath.Glob(filepath.Join(directory, "staging-*"))
	if err != nil || len(remaining) != contenders-1 {
		t.Fatalf("remaining staging paths = %d, %v; want %d", len(remaining), err, contenders-1)
	}
}

func TestPublishRejectsInvalidPathsBeforeFilesystemAccess(t *testing.T) {
	t.Parallel()

	valid := filepath.Join(privateDirectory(t), "missing")
	root := filepath.VolumeName(valid) + string(filepath.Separator)
	for _, test := range []struct {
		name        string
		staging     string
		destination string
	}{
		{name: "relative staging", staging: "staging", destination: valid + ".out"},
		{name: "relative destination", staging: valid, destination: "output"},
		{name: "unclean staging", staging: valid + "/../missing", destination: valid + ".out"},
		{name: "root destination", staging: valid, destination: root},
		{name: "same path", staging: valid, destination: valid},
		{name: "NUL", staging: valid + "\x00", destination: valid + ".out"},
		{name: "invalid UTF-8", staging: string([]byte{'/', 0xff}), destination: valid + ".out"},
		{
			name:        "overlong",
			staging:     "/" + strings.Repeat("a", MaxPathBytes),
			destination: valid + ".out",
		},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if err := Publish(test.staging, test.destination); CodeOf(err) != CodeInvalidPath {
				t.Fatalf("Publish() error = %v, want %s", err, CodeInvalidPath)
			}
		})
	}
}

func TestValidPathAcceptsExactByteBoundary(t *testing.T) {
	t.Parallel()

	exact := "/" + strings.Repeat("a", MaxPathBytes-1)
	if len(exact) != MaxPathBytes || !validPath(exact) {
		t.Fatalf("exact %d-byte absolute clean path was rejected", MaxPathBytes)
	}
}

func TestPublishRejectsUnsafeStaging(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		prepare func(*testing.T, string, string)
	}{
		{name: "missing", prepare: func(*testing.T, string, string) {}},
		{name: "empty", prepare: func(t *testing.T, path, _ string) {
			mustWrite(t, path, nil, 0o600)
		}},
		{name: "public mode", prepare: func(t *testing.T, path, _ string) {
			mustWrite(t, path, []byte("pack"), 0o600)
			// #nosec G302 -- this test deliberately makes the staging pack public.
			if err := os.Chmod(path, 0o644); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "special mode", prepare: func(t *testing.T, path, _ string) {
			mustWrite(t, path, []byte("pack"), 0o600)
			// #nosec G302 -- this test deliberately adds a forbidden special mode bit.
			if err := os.Chmod(path, 0o600|os.ModeSetuid); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "directory", prepare: func(t *testing.T, path, _ string) {
			if err := os.Mkdir(path, 0o700); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "symlink", prepare: func(t *testing.T, path, directory string) {
			target := filepath.Join(directory, "target")
			mustWrite(t, target, []byte("pack"), 0o600)
			if err := os.Symlink(target, path); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			directory := privateDirectory(t)
			staging := filepath.Join(directory, "staging")
			destination := filepath.Join(directory, "published")
			test.prepare(t, staging, directory)
			err := Publish(staging, destination)
			if CodeOf(err) != CodeSource {
				t.Fatalf("Publish() error = %v, want %s", err, CodeSource)
			}
			if test.name == "missing" && !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("missing staging error lost not-exist identity: %v", err)
			}
			assertAbsent(t, destination)
		})
	}
}

func TestPublishRejectsUnsafeStagingDirectories(t *testing.T) {
	t.Parallel()

	t.Run("public", func(t *testing.T) {
		directory := privateDirectory(t)
		// #nosec G302 -- this test deliberately makes the staging directory public.
		if err := os.Chmod(directory, 0o755); err != nil {
			t.Fatal(err)
		}
		staging := filepath.Join(directory, "staging")
		destination := filepath.Join(directory, "published")
		mustWrite(t, staging, []byte("pack"), 0o600)
		if err := Publish(staging, destination); CodeOf(err) != CodeSource {
			t.Fatalf("Publish() error = %v, want %s", err, CodeSource)
		}
		assertAbsent(t, destination)
	})

	t.Run("symlink", func(t *testing.T) {
		outer := privateDirectory(t)
		realDirectory := privateDirectory(t)
		staging := filepath.Join(realDirectory, "staging")
		mustWrite(t, staging, []byte("pack"), 0o600)
		linkDirectory := filepath.Join(outer, "staging-link")
		if err := os.Symlink(realDirectory, linkDirectory); err != nil {
			t.Fatal(err)
		}
		if err := Publish(
			filepath.Join(linkDirectory, "staging"),
			filepath.Join(outer, "published"),
		); CodeOf(err) != CodeSource {
			t.Fatalf("Publish() error = %v, want %s", err, CodeSource)
		}
		assertAbsent(t, filepath.Join(outer, "published"))
	})
}

func TestPublishErrorsDoNotExposePaths(t *testing.T) {
	t.Parallel()

	directory := privateDirectory(t)
	secret := filepath.Join(directory, "tenant-secret-missing")
	err := Publish(secret, filepath.Join(directory, "published"))
	if CodeOf(err) != CodeSource || strings.Contains(err.Error(), secret) ||
		strings.Contains(errors.Unwrap(err).Error(), secret) {
		t.Fatalf("Publish() exposed path or wrong code: %v", err)
	}
}

func TestCodeOfRejectsUnclassifiedErrors(t *testing.T) {
	t.Parallel()

	if got := CodeOf(errors.New("unclassified")); got != "" {
		t.Fatalf("CodeOf() = %q, want empty", got)
	}
}

func privateDirectory(t *testing.T) string {
	t.Helper()
	directory := t.TempDir()
	// #nosec G302 -- 0700 is the required private-directory mode, not a regular-file mode.
	if err := os.Chmod(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	return directory
}

func mustWrite(t *testing.T, path string, value []byte, mode os.FileMode) {
	t.Helper()
	// #nosec G306 -- tests deliberately exercise both the required 0600 and an unsafe mode.
	if err := os.WriteFile(path, value, mode); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	// #nosec G304 -- every caller passes a fixed name inside a test-owned temporary directory.
	value, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	return value
}

func assertAbsent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("path exists or Lstat failed: %v", err)
	}
}
