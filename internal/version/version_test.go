// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package version

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"testing"
)

func TestCurrentReportsExpectedIdentity(t *testing.T) {
	t.Parallel()

	got := Current()
	if got.SchemaVersion != 1 || got.Name != "breachsafe-evidence" {
		t.Fatalf("Current() identity = %#v", got)
	}
	if got.Version == "" || got.Commit == "" || got.GoVersion == "" {
		t.Fatalf("Current() has empty build identity: %#v", got)
	}
	if got.EpackCore.Version != "0.3.0" {
		t.Fatalf("ePack version = %q, want 0.3.0", got.EpackCore.Version)
	}
	if got.EpackCore.Commit != "878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8" {
		t.Fatalf("ePack commit = %q", got.EpackCore.Commit)
	}
	if got.EpackCore.SpecCommit != "9b44a84b5fbf23103e0240e148f5678667aa2613" {
		t.Fatalf("spec commit = %q", got.EpackCore.SpecCommit)
	}
	if got.EpackCore.ComponentsEnabled {
		t.Fatal("components_enabled = true, want false")
	}
}

func TestCurrentIdentityMatchesUpstreamLock(t *testing.T) {
	t.Parallel()

	file, err := os.Open("../../build/epack-core.lock.json")
	if err != nil {
		t.Fatalf("Open(epack-core.lock.json) error = %v", err)
	}
	t.Cleanup(func() {
		if err := file.Close(); err != nil {
			t.Errorf("Close(epack-core.lock.json) error = %v", err)
		}
	})
	var lock struct {
		Version string `json:"version"`
		Source  struct {
			Commit string `json:"commit"`
		} `json:"source"`
		ExpectedVersion struct {
			ComponentsEnabled bool `json:"components_enabled"`
		} `json:"expected_version"`
		EvidencePackSpecCommit string `json:"evidence_pack_spec_commit"`
	}
	if err := json.NewDecoder(file).Decode(&lock); err != nil {
		t.Fatalf("Decode(epack-core.lock.json) error = %v", err)
	}

	got := Current().EpackCore
	if got.Version != lock.Version || got.Commit != lock.Source.Commit ||
		got.SpecCommit != lock.EvidencePackSpecCommit || got.ComponentsEnabled != lock.ExpectedVersion.ComponentsEnabled {
		t.Fatalf("compiled ePack identity = %#v, lock = %#v", got, lock)
	}
}

func TestWriteJSONRoundTripsCurrentIdentity(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	if err := WriteJSON(&output); err != nil {
		t.Fatalf("WriteJSON() error = %v", err)
	}
	if !bytes.HasSuffix(output.Bytes(), []byte("\n")) {
		t.Fatalf("WriteJSON() output = %q, want trailing newline", output.String())
	}

	var got Info
	if err := json.Unmarshal(output.Bytes(), &got); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if got != Current() {
		t.Fatalf("round trip = %#v, want %#v", got, Current())
	}
}

func TestWriteJSONPreservesWriterError(t *testing.T) {
	t.Parallel()

	want := errors.New("write failed")
	if err := WriteJSON(errorWriter{err: want}); !errors.Is(err, want) {
		t.Fatalf("WriteJSON() error = %v, want wrapped writer error", err)
	}
}

type errorWriter struct {
	err error
}

func (w errorWriter) Write([]byte) (int, error) {
	return 0, w.err
}
