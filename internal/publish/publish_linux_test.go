// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

//go:build linux

package publish

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func TestPublishFailsClosedAcrossFilesystems(t *testing.T) {
	t.Parallel()

	stagingDirectory := privateDirectory(t)
	destinationDirectory, err := os.MkdirTemp("/dev/shm", "publish-cross-device.")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if removeErr := os.RemoveAll(destinationDirectory); removeErr != nil {
			t.Errorf("RemoveAll() error = %v", removeErr)
		}
	})
	// #nosec G302 -- 0700 is the required private-directory mode, not a regular-file mode.
	if err := os.Chmod(destinationDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	staging := filepath.Join(stagingDirectory, "staging")
	destination := filepath.Join(destinationDirectory, "published")
	mustWrite(t, staging, []byte("pack"), 0o600)

	err = Publish(staging, destination)
	if CodeOf(err) != CodeCrossDevice || !errors.Is(err, unix.EXDEV) {
		t.Fatalf("Publish() error = %v, want cross-device EXDEV", err)
	}
	if got := mustRead(t, staging); string(got) != "pack" {
		t.Fatalf("staging = %q, want pack", got)
	}
	assertAbsent(t, destination)
}
