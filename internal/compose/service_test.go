// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package compose

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/paul007ex/breachsafe-evidence/internal/epackcli"
)

func TestAdmitCopiesExactBytesInDeterministicRoleOrder(t *testing.T) {
	t.Parallel()

	contents := map[Role][]byte{
		RoleCBOM:  []byte(`{"bomFormat":"CycloneDX"}`),
		RoleOSCAL: []byte(`{"oscal-version":"1.1.2"}`),
		RolePDF:   []byte("%PDF-1.7\nexact-report\n"),
	}
	layout, request := admissionFixture(t, contents)

	result, err := Admit(context.Background(), request, layout)
	if err != nil {
		t.Fatalf("Admit() error = %v", err)
	}

	wantRoles := []Role{RoleCBOM, RoleOSCAL, RolePDF}
	gotRoles := make([]Role, 0, len(result.Artifacts))
	var wantTotal int64
	for _, artifact := range result.Artifacts {
		gotRoles = append(gotRoles, artifact.Role)
		wantTotal += int64(len(contents[artifact.Role]))
		wantPath, _ := destinationFor(artifact.Role, layout)
		if artifact.Path != wantPath || artifact.Size != int64(len(contents[artifact.Role])) ||
			artifact.SHA256 != digest(contents[artifact.Role]) {
			t.Fatalf("artifact = %#v", artifact)
		}
		got, readErr := os.ReadFile(artifact.Path)
		if readErr != nil {
			t.Fatalf("ReadFile(%s) error = %v", artifact.Role, readErr)
		}
		if !reflect.DeepEqual(got, contents[artifact.Role]) {
			t.Fatalf("%s bytes = %q, want %q", artifact.Role, got, contents[artifact.Role])
		}
		info, statErr := os.Stat(artifact.Path)
		if statErr != nil {
			t.Fatalf("Stat(%s) error = %v", artifact.Role, statErr)
		}
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("%s mode = %o, want 600", artifact.Role, info.Mode().Perm())
		}
	}
	if !reflect.DeepEqual(gotRoles, wantRoles) {
		t.Fatalf("roles = %#v, want %#v", gotRoles, wantRoles)
	}
	if result.TotalBytes != wantTotal {
		t.Fatalf("TotalBytes = %d, want %d", result.TotalBytes, wantTotal)
	}
}

func TestAdmitRejectsInvalidRequestBeforeSourceAccess(t *testing.T) {
	t.Parallel()

	layout := privateLayout(t)
	missing := filepath.Join(t.TempDir(), "source-does-not-exist")
	valid := Source{Role: RoleCBOM, Path: missing, SHA256: strings.Repeat("0", 64)}
	validRequest := Request{Sources: []Source{
		valid,
		{Role: RoleOSCAL, Path: missing, SHA256: strings.Repeat("1", 64)},
		{Role: RolePDF, Path: missing, SHA256: strings.Repeat("2", 64)},
	}}

	for _, test := range []struct {
		name   string
		mutate func(Request, epackcli.Layout) (Request, epackcli.Layout)
	}{
		{
			name: "missing role",
			mutate: func(request Request, layout epackcli.Layout) (Request, epackcli.Layout) {
				request.Sources = request.Sources[:2]
				return request, layout
			},
		},
		{
			name: "duplicate role",
			mutate: func(request Request, layout epackcli.Layout) (Request, epackcli.Layout) {
				request.Sources[2].Role = RoleOSCAL
				return request, layout
			},
		},
		{
			name: "unknown role",
			mutate: func(request Request, layout epackcli.Layout) (Request, epackcli.Layout) {
				request.Sources[0].Role = Role("attacker\nsecret")
				return request, layout
			},
		},
		{
			name: "relative path",
			mutate: func(request Request, layout epackcli.Layout) (Request, epackcli.Layout) {
				request.Sources[0].Path = "relative.json"
				return request, layout
			},
		},
		{
			name: "invalid UTF-8 path",
			mutate: func(request Request, layout epackcli.Layout) (Request, epackcli.Layout) {
				request.Sources[0].Path = string([]byte{'/', 0xff})
				return request, layout
			},
		},
		{
			name: "NUL path",
			mutate: func(request Request, layout epackcli.Layout) (Request, epackcli.Layout) {
				request.Sources[0].Path = "/source\x00.json"
				return request, layout
			},
		},
		{
			name: "overlong path",
			mutate: func(request Request, layout epackcli.Layout) (Request, epackcli.Layout) {
				request.Sources[0].Path = "/" + strings.Repeat("a", MaxSourcePathBytes)
				return request, layout
			},
		},
		{
			name: "uppercase digest",
			mutate: func(request Request, layout epackcli.Layout) (Request, epackcli.Layout) {
				request.Sources[0].SHA256 = strings.Repeat("A", 64)
				return request, layout
			},
		},
		{
			name: "short digest",
			mutate: func(request Request, layout epackcli.Layout) (Request, epackcli.Layout) {
				request.Sources[0].SHA256 = "00"
				return request, layout
			},
		},
		{
			name: "mutated layout",
			mutate: func(request Request, layout epackcli.Layout) (Request, epackcli.Layout) {
				layout.Report += ".attacker"
				return request, layout
			},
		},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			request := cloneRequest(validRequest)
			request, testLayout := test.mutate(request, layout)
			_, err := Admit(context.Background(), request, testLayout)
			if CodeOf(err) != CodeInvalidRequest {
				t.Fatalf("Admit() error = %v, want %s", err, CodeInvalidRequest)
			}
			if strings.Contains(err.Error(), "attacker") || strings.Contains(err.Error(), missing) {
				t.Fatalf("error exposed caller data: %q", err)
			}
		})
	}
}

func TestAdmitRejectsNonPrivateLayoutAndInvalidBounds(t *testing.T) {
	t.Parallel()

	contents := standardContents()
	layout, request := admissionFixture(t, contents)
	// #nosec G302 -- this test deliberately makes the workspace public to prove rejection.
	if err := os.Chmod(filepath.Dir(layout.CBOM), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Admit(context.Background(), request, layout); CodeOf(err) != CodeInvalidRequest {
		t.Fatalf("Admit(public layout) error = %v, want %s", err, CodeInvalidRequest)
	}

	private := privateLayout(t)
	for _, bounds := range []limits{
		{},
		{maxArtifactBytes: 2, maxTotalBytes: 1, maxPathBytes: 1},
		{maxArtifactBytes: 1, maxTotalBytes: 3, maxPathBytes: 0},
	} {
		if _, err := admit(context.Background(), request, private, bounds); CodeOf(err) != CodeInvalidRequest {
			t.Fatalf("admit(%#v) error = %v, want %s", bounds, err, CodeInvalidRequest)
		}
	}
}

func TestValidateRequestAcceptsExactPathAndDigestBoundaries(t *testing.T) {
	t.Parallel()

	layout := privateLayout(t)
	exactPath := "/" + strings.Repeat("a", MaxSourcePathBytes-1)
	request := Request{Sources: []Source{
		{Role: RoleCBOM, Path: exactPath, SHA256: strings.Repeat("a", sha256.Size*2)},
		{Role: RoleOSCAL, Path: "/oscal", SHA256: strings.Repeat("b", sha256.Size*2)},
		{Role: RolePDF, Path: "/pdf", SHA256: strings.Repeat("c", sha256.Size*2)},
	}}
	sources, err := validateRequest(request, layout, productionLimits())
	if err != nil {
		t.Fatalf("validateRequest(exact boundaries) error = %v", err)
	}
	if sources[RoleCBOM].Path != exactPath {
		t.Fatalf("exact-boundary path was not preserved")
	}
}

func TestAdmitSourceFailureDoesNotExposeCallerPath(t *testing.T) {
	t.Parallel()

	layout := privateLayout(t)
	secretPath := filepath.Join(t.TempDir(), "tenant-secret-does-not-exist")
	request := Request{Sources: []Source{
		{Role: RoleCBOM, Path: secretPath, SHA256: strings.Repeat("a", sha256.Size*2)},
		{Role: RoleOSCAL, Path: "/does-not-exist-oscal", SHA256: strings.Repeat("b", sha256.Size*2)},
		{Role: RolePDF, Path: "/does-not-exist-pdf", SHA256: strings.Repeat("c", sha256.Size*2)},
	}}
	_, err := Admit(context.Background(), request, layout)
	if CodeOf(err) != CodeSource {
		t.Fatalf("Admit() error = %v, want %s", err, CodeSource)
	}
	if strings.Contains(err.Error(), secretPath) || strings.Contains(errors.Unwrap(err).Error(), secretPath) {
		t.Fatalf("source failure exposed caller path: %v", err)
	}
}

func TestAdmitClassifiesContextBeforeFilesystemAccess(t *testing.T) {
	t.Parallel()

	var nilContext context.Context
	if _, err := Admit(nilContext, Request{}, epackcli.Layout{}); CodeOf(err) != CodeInvalidRequest {
		t.Fatalf("Admit(nil context) error = %v, want %s", err, CodeInvalidRequest)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Admit(canceled, Request{}, epackcli.Layout{}); CodeOf(err) != CodeCanceled ||
		!errors.Is(err, context.Canceled) {
		t.Fatalf("Admit(canceled) error = %v, want wrapped cancellation", err)
	}
	deadline, deadlineCancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer deadlineCancel()
	if _, err := Admit(deadline, Request{}, epackcli.Layout{}); CodeOf(err) != CodeDeadline ||
		!errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Admit(expired) error = %v, want wrapped deadline", err)
	}
}

func TestAdmitEnforcesArtifactAndAggregateBoundaries(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name     string
		contents map[Role][]byte
		bounds   limits
		wantCode Code
	}{
		{
			name: "exact artifact and total boundaries",
			contents: map[Role][]byte{
				RoleCBOM: []byte("1234"), RoleOSCAL: []byte("5678"), RolePDF: []byte("abcd"),
			},
			bounds: limits{maxArtifactBytes: 4, maxTotalBytes: 12, maxPathBytes: MaxSourcePathBytes},
		},
		{
			name: "one byte over artifact boundary",
			contents: map[Role][]byte{
				RoleCBOM: []byte("1234"), RoleOSCAL: []byte("56789"), RolePDF: []byte("abcd"),
			},
			bounds:   limits{maxArtifactBytes: 4, maxTotalBytes: 12, maxPathBytes: MaxSourcePathBytes},
			wantCode: CodeLimit,
		},
		{
			name: "one byte over aggregate boundary",
			contents: map[Role][]byte{
				RoleCBOM: []byte("1234"), RoleOSCAL: []byte("5678"), RolePDF: []byte("abcde"),
			},
			bounds:   limits{maxArtifactBytes: 5, maxTotalBytes: 12, maxPathBytes: MaxSourcePathBytes},
			wantCode: CodeLimit,
		},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			layout, request := admissionFixture(t, test.contents)
			result, err := admit(context.Background(), request, layout, test.bounds)
			if CodeOf(err) != test.wantCode {
				t.Fatalf("admit() = %#v, %v; want code %q", result, err, test.wantCode)
			}
			if test.wantCode == "" {
				if result.TotalBytes != test.bounds.maxTotalBytes {
					t.Fatalf("TotalBytes = %d, want %d", result.TotalBytes, test.bounds.maxTotalBytes)
				}
				return
			}
			assertNoAdmittedFiles(t, layout)
		})
	}
}

func TestAdmitDigestMismatchCleansCreatedFiles(t *testing.T) {
	t.Parallel()

	layout, request := admissionFixture(t, standardContents())
	request.Sources[2].SHA256 = strings.Repeat("0", 64) // OSCAL is deliberately third in request order.
	if _, err := Admit(context.Background(), request, layout); CodeOf(err) != CodeDigest {
		t.Fatalf("Admit() error = %v, want %s", err, CodeDigest)
	}
	assertNoAdmittedFiles(t, layout)
}

func TestAdmitCollisionPreservesExistingDestination(t *testing.T) {
	t.Parallel()

	layout, request := admissionFixture(t, standardContents())
	existing := []byte("preserve-me")
	if err := os.WriteFile(layout.Report, existing, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Admit(context.Background(), request, layout); CodeOf(err) != CodeDestination {
		t.Fatalf("Admit() error = %v, want %s", err, CodeDestination)
	}
	got, err := os.ReadFile(layout.Report)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, existing) {
		t.Fatalf("existing destination = %q, want %q", got, existing)
	}
	for _, path := range []string{layout.CBOM, layout.OSCAL} {
		if _, statErr := os.Lstat(path); !os.IsNotExist(statErr) {
			t.Fatalf("created path was not cleaned: %s (%v)", filepath.Base(path), statErr)
		}
	}
}

func TestAdmitCollisionPreservesExistingDestinationSymlink(t *testing.T) {
	t.Parallel()

	layout, request := admissionFixture(t, standardContents())
	target := filepath.Join(filepath.Dir(layout.Report), "existing-target")
	wantTarget := []byte("preserve-target")
	if err := os.WriteFile(target, wantTarget, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, layout.Report); err != nil {
		t.Fatal(err)
	}
	if _, err := Admit(context.Background(), request, layout); CodeOf(err) != CodeDestination {
		t.Fatalf("Admit() error = %v, want %s", err, CodeDestination)
	}
	info, err := os.Lstat(layout.Report)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("existing destination symlink was not preserved: %v", err)
	}
	// #nosec G304 -- target is a fixed name inside this test's private temporary directory.
	got, err := os.ReadFile(target)
	if err != nil || !reflect.DeepEqual(got, wantTarget) {
		t.Fatalf("existing target = %q, %v; want %q", got, err, wantTarget)
	}
	for _, path := range []string{layout.CBOM, layout.OSCAL} {
		if _, statErr := os.Lstat(path); !os.IsNotExist(statErr) {
			t.Fatalf("created path was not cleaned: %s (%v)", filepath.Base(path), statErr)
		}
	}
}

func TestCopyOpenedUsesApprovedDescriptorAfterPathReplacement(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()
	sourcePath := filepath.Join(directory, "source")
	approved := []byte("approved")
	if err := os.WriteFile(sourcePath, approved, 0o600); err != nil {
		t.Fatal(err)
	}
	source, info, err := openSource(sourcePath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := source.Close(); closeErr != nil {
			t.Errorf("Close(source) error = %v", closeErr)
		}
	})
	if err := os.Rename(sourcePath, sourcePath+".opened"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sourcePath, []byte("replacement"), 0o600); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(directory, "private-copy")
	artifact, created, err := copyOpened(
		context.Background(),
		source,
		info,
		Source{Role: RoleCBOM, Path: sourcePath, SHA256: digest(approved)},
		destination,
		int64(len(approved)),
	)
	if err != nil || !created || artifact.SHA256 != digest(approved) {
		t.Fatalf("copyOpened() = %#v, %t, %v", artifact, created, err)
	}
	// #nosec G304 -- destination is a fixed name inside this test's private temporary directory.
	got, readErr := os.ReadFile(destination)
	if readErr != nil || !reflect.DeepEqual(got, approved) {
		t.Fatalf("private bytes = %q, %v; want approved descriptor", got, readErr)
	}
}

func TestCopyOpenedRejectsGrowthShrinkAndCancellation(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name     string
		mutate   func(*testing.T, string)
		expected string
		ctx      func() context.Context
		wantCode Code
	}{
		{
			name: "growth",
			mutate: func(t *testing.T, path string) {
				t.Helper()
				// #nosec G304 -- path is a fixed name inside this test's private temporary directory.
				file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := file.Write([]byte("5")); err != nil {
					t.Fatal(err)
				}
				if err := file.Close(); err != nil {
					t.Fatal(err)
				}
			},
			expected: digest([]byte("12345")),
			ctx:      context.Background,
			wantCode: CodeLimit,
		},
		{
			name: "shrink to zero",
			mutate: func(t *testing.T, path string) {
				t.Helper()
				if err := os.Truncate(path, 0); err != nil {
					t.Fatal(err)
				}
			},
			expected: digest(nil),
			ctx:      context.Background,
			wantCode: CodeSource,
		},
		{
			name:     "cancellation",
			mutate:   func(*testing.T, string) {},
			expected: digest([]byte("1234")),
			ctx: func() context.Context {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				return ctx
			},
			wantCode: CodeCanceled,
		},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			directory := t.TempDir()
			path := filepath.Join(directory, "source")
			if err := os.WriteFile(path, []byte("1234"), 0o600); err != nil {
				t.Fatal(err)
			}
			file, info, err := openSource(path)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if closeErr := file.Close(); closeErr != nil {
					t.Errorf("Close(source) error = %v", closeErr)
				}
			})
			test.mutate(t, path)
			destination := filepath.Join(directory, "private-copy")
			_, created, err := copyOpened(
				test.ctx(),
				file,
				info,
				Source{Role: RoleCBOM, Path: path, SHA256: test.expected},
				destination,
				4,
			)
			if !created || CodeOf(err) != test.wantCode {
				t.Fatalf("copyOpened() = created %t, error %v; want true, %s", created, err, test.wantCode)
			}
			if cleanupErr := cleanup([]string{destination}); cleanupErr != nil {
				t.Fatal(cleanupErr)
			}
			if _, statErr := os.Lstat(destination); !os.IsNotExist(statErr) {
				t.Fatalf("private copy remains after cleanup: %v", statErr)
			}
		})
	}
}

func TestProductionLimitsAreFrozen(t *testing.T) {
	t.Parallel()

	if MaxArtifactBytes != 104_857_600 || MaxTotalBytes != 314_572_800 ||
		MaxSourcePathBytes != 4_096 || productionLimits() != (limits{
		maxArtifactBytes: 104_857_600,
		maxTotalBytes:    314_572_800,
		maxPathBytes:     4_096,
	}) {
		t.Fatalf("production limits drifted: %#v", productionLimits())
	}
}

func TestCodeOfRejectsUnclassifiedErrors(t *testing.T) {
	t.Parallel()

	if got := CodeOf(errors.New("unclassified")); got != "" {
		t.Fatalf("CodeOf() = %q, want empty", got)
	}
}

func admissionFixture(t *testing.T, contents map[Role][]byte) (epackcli.Layout, Request) {
	t.Helper()

	layout := privateLayout(t)
	sourceDirectory := t.TempDir()
	sources := make(map[Role]Source, roleCount)
	for _, role := range roleOrder {
		value, found := contents[role]
		if !found {
			t.Fatalf("missing test content for %s", role)
		}
		path := filepath.Join(sourceDirectory, string(role))
		if err := os.WriteFile(path, value, 0o600); err != nil {
			t.Fatal(err)
		}
		sources[role] = Source{Role: role, Path: path, SHA256: digest(value)}
	}
	return layout, Request{Sources: []Source{
		sources[RolePDF],
		sources[RoleCBOM],
		sources[RoleOSCAL],
	}}
}

func privateLayout(t *testing.T) epackcli.Layout {
	t.Helper()

	directory := t.TempDir()
	// #nosec G302 -- 0700 is the required private-directory mode, not a regular-file mode.
	if err := os.Chmod(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	return epackcli.Layout{
		CBOM:        filepath.Join(directory, "qureddy-cbom.cdx.json"),
		OSCAL:       filepath.Join(directory, "qureddy-poam.oscal.json"),
		Report:      filepath.Join(directory, "quantum-readiness.pdf"),
		StagingPack: filepath.Join(directory, "evidence.staging.epack"),
	}
}

func standardContents() map[Role][]byte {
	return map[Role][]byte{
		RoleCBOM:  []byte("cbom"),
		RoleOSCAL: []byte("oscal"),
		RolePDF:   []byte("report"),
	}
}

func digest(value []byte) string {
	sum := sha256.Sum256(value)
	return hex.EncodeToString(sum[:])
}

func cloneRequest(request Request) Request {
	return Request{Sources: append([]Source(nil), request.Sources...)}
}

func assertNoAdmittedFiles(t *testing.T, layout epackcli.Layout) {
	t.Helper()

	for _, path := range []string{layout.CBOM, layout.OSCAL, layout.Report} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatalf("admitted file remains: %s (%v)", filepath.Base(path), err)
		}
	}
}
