// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

//go:build darwin || linux

package compose

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestAdmitRejectsSymlinkDirectoryAndFIFOWithoutBlocking(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		prepare func(*testing.T, string, string) string
	}{
		{
			name: "symlink",
			prepare: func(t *testing.T, path string, directory string) string {
				t.Helper()
				target := filepath.Join(directory, "symlink-target")
				if err := os.WriteFile(target, []byte("target"), 0o600); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(target, path); err != nil {
					t.Fatal(err)
				}
				return path
			},
		},
		{
			name: "empty regular file",
			prepare: func(t *testing.T, path string, _ string) string {
				t.Helper()
				if err := os.WriteFile(path, nil, 0o600); err != nil {
					t.Fatal(err)
				}
				return path
			},
		},
		{
			name: "directory",
			prepare: func(t *testing.T, path string, _ string) string {
				t.Helper()
				if err := os.Mkdir(path, 0o700); err != nil {
					t.Fatal(err)
				}
				return path
			},
		},
		{
			name: "FIFO",
			prepare: func(t *testing.T, path string, _ string) string {
				t.Helper()
				if err := unix.Mkfifo(path, 0o600); err != nil {
					t.Fatal(err)
				}
				return path
			},
		},
		{
			name: "socket",
			prepare: func(t *testing.T, _ string, _ string) string {
				t.Helper()
				directory, err := os.MkdirTemp("/tmp", "breachsafe-evidence-socket.")
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() {
					if removeErr := os.RemoveAll(directory); removeErr != nil {
						t.Errorf("RemoveAll(socket directory) error = %v", removeErr)
					}
				})
				path := filepath.Join(directory, "source.sock")
				listener, err := net.Listen("unix", path)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() {
					if closeErr := listener.Close(); closeErr != nil {
						t.Errorf("Close(socket) error = %v", closeErr)
					}
				})
				return path
			},
		},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			layout, request := admissionFixture(t, standardContents())
			path := request.Sources[1].Path // CBOM is deliberately second in request order.
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			request.Sources[1].Path = test.prepare(t, path, filepath.Dir(path))
			started := time.Now()
			if _, err := Admit(context.Background(), request, layout); CodeOf(err) != CodeSource {
				t.Fatalf("Admit() error = %v, want %s", err, CodeSource)
			}
			if elapsed := time.Since(started); elapsed >= time.Second {
				t.Fatalf("special-file rejection took %s, want under 1s", elapsed)
			}
			assertNoAdmittedFiles(t, layout)
		})
	}
}

func TestAdmitRejectsDeviceWithoutBlocking(t *testing.T) {
	t.Parallel()

	layout, request := admissionFixture(t, standardContents())
	request.Sources[1].Path = "/dev/null" // CBOM is deliberately second in request order.
	started := time.Now()
	if _, err := Admit(context.Background(), request, layout); CodeOf(err) != CodeSource {
		t.Fatalf("Admit() error = %v, want %s", err, CodeSource)
	}
	if elapsed := time.Since(started); elapsed >= time.Second {
		t.Fatalf("device rejection took %s, want under 1s", elapsed)
	}
	assertNoAdmittedFiles(t, layout)
}
