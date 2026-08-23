// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package compose

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/paul007ex/breachsafe-evidence/internal/epackcli"
	"github.com/paul007ex/breachsafe-evidence/internal/publish"
)

type fakeCore struct {
	layout epackcli.Layout
	build  func(context.Context, epackcli.BuildMetadata) (epackcli.VerifiedPack, error)
}

func (f *fakeCore) Layout() epackcli.Layout {
	return f.layout
}

func (f *fakeCore) BuildAndVerify(
	ctx context.Context,
	metadata epackcli.BuildMetadata,
) (epackcli.VerifiedPack, error) {
	return f.build(ctx, metadata)
}

type corePlan struct {
	factoryError error
	buildError   error
	pack         []byte
	writePack    func(epackcli.Layout) error
	returnedPath string
	beforeReturn func(epackcli.Layout) error
	waitForDone  bool
}

type attemptObservation struct {
	config        epackcli.Config
	workspace     string
	workspaceMode os.FileMode
	buildCalls    int
	publishCalls  int
}

func TestSealPublishesVerifiedPackAndRemovesPrivateWorkspace(t *testing.T) {
	t.Parallel()

	request := sealRequest(t)
	parent := privateOutputDirectory(t)
	// #nosec G302 -- read/execute bits are allowed; group/world write bits are forbidden.
	if err := os.Chmod(parent, 0o755); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(parent, "evidence.epack")
	externalTarget := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(externalTarget, []byte("preserve"), 0o600); err != nil {
		t.Fatal(err)
	}
	pack := []byte("official-pack-bytes")
	observation := &attemptObservation{}
	plan := corePlan{
		pack: pack,
		beforeReturn: func(layout epackcli.Layout) error {
			cache := filepath.Join(filepath.Dir(layout.CBOM), "cache")
			if err := os.Mkdir(cache, 0o700); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(cache, "entry"), []byte("cache"), 0o600); err != nil {
				return err
			}
			return os.Symlink(externalTarget, filepath.Join(filepath.Dir(layout.CBOM), "outside-link"))
		},
	}
	operations := fakeAttemptOperations(t, plan, observation)
	originalPublish := operations.publish
	operations.publish = func(staging, final string) error {
		entries, err := os.ReadDir(filepath.Dir(staging))
		if err != nil || len(entries) != 1 || entries[0].Name() != filepath.Base(staging) {
			t.Fatalf("pre-publication workspace = %#v, %v", entries, err)
		}
		return originalPublish(staging, final)
	}

	result, err := seal(
		context.Background(),
		request,
		testSealConfig(destination),
		testAttemptLimits(),
		operations,
	)
	if err != nil {
		t.Fatalf("seal() error = %v", err)
	}
	if got := readFile(t, destination); !reflect.DeepEqual(got, pack) {
		t.Fatalf("published bytes = %q, want %q", got, pack)
	}
	info, statErr := os.Stat(destination)
	if statErr != nil || info.Mode() != 0o600 {
		t.Fatalf("published mode = %v, %v; want 0600", info, statErr)
	}
	wantCore := testCoreIdentity()
	if result.Stream != "breachsafe/evidence" ||
		result.PackDigest != "sha256:"+strings.Repeat("a", 64) ||
		result.FileSHA256 != digest(pack) || result.PackBytes != int64(len(pack)) ||
		result.ArtifactCount != 3 || result.InputBytes != 15 || result.Core != wantCore ||
		!result.WorkspaceRemoved {
		t.Fatalf("SealResult = %#v", result)
	}
	if observation.buildCalls != 1 || observation.publishCalls != 1 {
		t.Fatalf("build calls = %d, publish calls = %d", observation.buildCalls, observation.publishCalls)
	}
	assertAttemptConfig(t, observation, parent, testAttemptLimits())
	assertPathAbsent(t, observation.workspace)
	if got := readFile(t, externalTarget); string(got) != "preserve" {
		t.Fatalf("symlink target = %q, want preserve", got)
	}
}

func TestConcurrentSealAttemptsHaveExactlyOnePublishedWinner(t *testing.T) {
	t.Parallel()

	const contenders = 32
	request := sealRequest(t)
	parent := privateOutputDirectory(t)
	destination := filepath.Join(parent, "evidence.epack")
	config := testSealConfig(destination)
	results := make(chan error, contenders)
	start := make(chan struct{})

	for range contenders {
		go func() {
			<-start
			operations := productionAttemptOperations()
			operations.newCore = concurrentCoreFactory
			result, err := seal(context.Background(), request, config, testAttemptLimits(), operations)
			if err == nil && !result.WorkspaceRemoved {
				err = errors.New("successful concurrent attempt retained its workspace")
			}
			results <- err
		}()
	}
	close(start)

	successes := 0
	collisions := 0
	for range contenders {
		err := <-results
		switch publish.CodeOf(err) {
		case "":
			if err != nil {
				t.Fatalf("unexpected concurrent attempt error: %v", err)
			}
			successes++
		case publish.CodeCollision:
			collisions++
		default:
			t.Fatalf("unexpected concurrent attempt error: %v", err)
		}
	}
	if successes != 1 || collisions != contenders-1 {
		t.Fatalf("successes = %d, collisions = %d", successes, collisions)
	}
	if got := readFile(t, destination); string(got) != "pack" {
		t.Fatalf("published bytes = %q, want pack", got)
	}
	assertNoAttemptDirectories(t, parent)
}

func TestSealCleansEveryPreCommitFailure(t *testing.T) {
	t.Parallel()

	coreFailure := &epackcli.Error{Code: epackcli.CodeBuild, ExitCode: 9}
	for _, test := range []struct {
		name        string
		plan        corePlan
		mutate      func(Request)
		wantCode    Code
		wantCore    epackcli.Code
		wantPublish publish.Code
		preexisting []byte
	}{
		{
			name:     "core factory",
			plan:     corePlan{factoryError: &epackcli.Error{Code: epackcli.CodeIdentity, ExitCode: -1}},
			wantCore: epackcli.CodeIdentity,
		},
		{
			name: "admission",
			plan: corePlan{pack: []byte("pack")},
			mutate: func(request Request) {
				request.Sources[0].SHA256 = strings.Repeat("0", 64)
			},
			wantCode: CodeDigest,
		},
		{
			name:     "core build after partial output",
			plan:     corePlan{pack: []byte("partial"), buildError: coreFailure},
			wantCore: epackcli.CodeBuild,
		},
		{
			name:     "verified path mismatch",
			plan:     corePlan{pack: []byte("pack"), returnedPath: "/attacker/result.epack"},
			wantCode: CodeOutput,
		},
		{
			name:        "publication collision",
			plan:        corePlan{pack: []byte("pack")},
			wantPublish: publish.CodeCollision,
			preexisting: []byte("existing"),
		},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			request := sealRequest(t)
			if test.mutate != nil {
				test.mutate(request)
			}
			parent := privateOutputDirectory(t)
			destination := filepath.Join(parent, "evidence.epack")
			if test.preexisting != nil {
				if err := os.WriteFile(destination, test.preexisting, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			observation := &attemptObservation{}
			result, err := seal(
				context.Background(), request, testSealConfig(destination), testAttemptLimits(),
				fakeAttemptOperations(t, test.plan, observation),
			)
			if result != (SealResult{}) || CodeOf(err) != test.wantCode ||
				epackcli.CodeOf(err) != test.wantCore || publish.CodeOf(err) != test.wantPublish {
				t.Fatalf("seal() = %#v, %v; want codes %q/%q/%q", result, err,
					test.wantCode, test.wantCore, test.wantPublish)
			}
			assertPathAbsent(t, observation.workspace)
			if test.preexisting == nil {
				assertPathAbsent(t, destination)
			} else if got := readFile(t, destination); !reflect.DeepEqual(got, test.preexisting) {
				t.Fatalf("existing destination = %q, want %q", got, test.preexisting)
			}
			assertNoAttemptDirectories(t, parent)
		})
	}
}

func TestSealRejectsUnsafeAndExcessiveVerifiedPacks(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name     string
		write    func(epackcli.Layout) error
		pack     []byte
		wantCode Code
	}{
		{name: "missing", write: func(epackcli.Layout) error { return nil }, wantCode: CodeOutput},
		{name: "empty", pack: []byte{}, wantCode: CodeOutput},
		{
			name: "public mode",
			write: func(layout epackcli.Layout) error {
				if err := os.WriteFile(layout.StagingPack, []byte("pack"), 0o600); err != nil {
					return err
				}
				// #nosec G302 -- this test deliberately makes the verified staging pack public.
				return os.Chmod(layout.StagingPack, 0o644)
			},
			wantCode: CodeOutput,
		},
		{
			name: "special mode",
			write: func(layout epackcli.Layout) error {
				if err := os.WriteFile(layout.StagingPack, []byte("pack"), 0o600); err != nil {
					return err
				}
				return os.Chmod(layout.StagingPack, 0o600|os.ModeSetuid)
			},
			wantCode: CodeOutput,
		},
		{
			name: "directory",
			write: func(layout epackcli.Layout) error {
				return os.Mkdir(layout.StagingPack, 0o700)
			},
			wantCode: CodeOutput,
		},
		{
			name: "symlink",
			write: func(layout epackcli.Layout) error {
				target := filepath.Join(filepath.Dir(layout.StagingPack), "target")
				if err := os.WriteFile(target, []byte("pack"), 0o600); err != nil {
					return err
				}
				return os.Symlink(target, layout.StagingPack)
			},
			wantCode: CodeOutput,
		},
		{name: "one byte over", pack: []byte("12345"), wantCode: CodeOutputLimit},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			parent := privateOutputDirectory(t)
			destination := filepath.Join(parent, "evidence.epack")
			observation := &attemptObservation{}
			plan := corePlan{pack: test.pack, writePack: test.write}
			bounds := testAttemptLimits()
			bounds.maxPackBytes = 4
			result, err := seal(
				context.Background(), sealRequest(t), testSealConfig(destination), bounds,
				fakeAttemptOperations(t, plan, observation),
			)
			if result != (SealResult{}) || CodeOf(err) != test.wantCode {
				t.Fatalf("seal() = %#v, %v; want %s", result, err, test.wantCode)
			}
			assertPathAbsent(t, destination)
			assertNoAttemptDirectories(t, parent)
		})
	}
}

func TestSealAcceptsExactPackBoundary(t *testing.T) {
	t.Parallel()

	parent := privateOutputDirectory(t)
	destination := filepath.Join(parent, "evidence.epack")
	bounds := testAttemptLimits()
	bounds.maxPackBytes = 4
	result, err := seal(
		context.Background(), sealRequest(t), testSealConfig(destination), bounds,
		fakeAttemptOperations(t, corePlan{pack: []byte("1234")}, &attemptObservation{}),
	)
	if err != nil || result.PackBytes != 4 || result.FileSHA256 != digest([]byte("1234")) {
		t.Fatalf("seal() = %#v, %v; want exact four-byte pack", result, err)
	}
}

func TestSealClassifiesCancellationAndDeadline(t *testing.T) {
	t.Parallel()

	parent := privateOutputDirectory(t)
	destination := filepath.Join(parent, "evidence.epack")
	config := testSealConfig(destination)

	var nilContext context.Context
	if _, err := seal(nilContext, Request{}, config, testAttemptLimits(), attemptOperations{}); CodeOf(err) != CodeSealInvalid {
		t.Fatalf("seal(nil) error = %v, want %s", err, CodeSealInvalid)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	observation := &attemptObservation{}
	if _, err := seal(
		canceled, Request{}, config, testAttemptLimits(),
		fakeAttemptOperations(t, corePlan{}, observation),
	); CodeOf(err) != CodeSealCanceled || !errors.Is(err, context.Canceled) {
		t.Fatalf("seal(canceled) error = %v, want wrapped cancellation", err)
	}
	if observation.workspace != "" {
		t.Fatalf("canceled seal created workspace %q", observation.workspace)
	}

	bounds := testAttemptLimits()
	bounds.maxDuration = 20 * time.Millisecond
	observation = &attemptObservation{}
	_, err := seal(
		context.Background(), sealRequest(t), config, bounds,
		fakeAttemptOperations(t, corePlan{waitForDone: true}, observation),
	)
	if CodeOf(err) != CodeSealDeadline || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("seal(deadline) error = %v, want wrapped deadline", err)
	}
	assertPathAbsent(t, observation.workspace)
	assertPathAbsent(t, destination)
}

func TestSealCleanupFailureBehaviorHonorsCommitPoint(t *testing.T) {
	t.Parallel()

	t.Run("pre-publication cleanup blocks publish", func(t *testing.T) {
		t.Parallel()

		parent := privateOutputDirectory(t)
		destination := filepath.Join(parent, "evidence.epack")
		observation := &attemptObservation{}
		operations := fakeAttemptOperations(t, corePlan{pack: []byte("pack")}, observation)
		operations.removeAll = func(path string) error {
			if filepath.Base(path) == "quantum-readiness.pdf" {
				return errors.New("injected pre-publication cleanup failure")
			}
			return os.RemoveAll(path)
		}
		_, err := seal(
			context.Background(), sealRequest(t), testSealConfig(destination), testAttemptLimits(), operations,
		)
		if CodeOf(err) != CodeSealCleanup || observation.publishCalls != 0 {
			t.Fatalf("seal() error = %v, publish calls = %d", err, observation.publishCalls)
		}
		assertPathAbsent(t, destination)
		assertPathAbsent(t, observation.workspace)
	})

	t.Run("failed-attempt cleanup failure is primary", func(t *testing.T) {
		t.Parallel()

		parent := privateOutputDirectory(t)
		destination := filepath.Join(parent, "evidence.epack")
		observation := &attemptObservation{}
		operations := fakeAttemptOperations(t, corePlan{
			factoryError: &epackcli.Error{Code: epackcli.CodeIdentity, ExitCode: -1},
		}, observation)
		operations.removeAll = func(string) error {
			return errors.New("injected attempt cleanup failure")
		}
		_, err := seal(
			context.Background(), sealRequest(t), testSealConfig(destination), testAttemptLimits(), operations,
		)
		if CodeOf(err) != CodeSealCleanup || epackcli.CodeOf(err) != epackcli.CodeIdentity {
			t.Fatalf("seal() error = %v, want cleanup retaining core identity", err)
		}
		if strings.Contains(err.Error(), observation.workspace) ||
			strings.Contains(errors.Unwrap(err).Error(), observation.workspace) {
			t.Fatalf("cleanup error exposed private path: %v", err)
		}
		t.Cleanup(func() {
			if removeErr := os.RemoveAll(observation.workspace); removeErr != nil {
				t.Errorf("RemoveAll(workspace) error = %v", removeErr)
			}
		})
	})

	t.Run("post-publication empty-directory failure is a warning", func(t *testing.T) {
		t.Parallel()

		parent := privateOutputDirectory(t)
		destination := filepath.Join(parent, "evidence.epack")
		observation := &attemptObservation{}
		operations := fakeAttemptOperations(t, corePlan{pack: []byte("pack")}, observation)
		operations.removeDir = func(string) error {
			return errors.New("injected empty-directory removal failure")
		}
		result, err := seal(
			context.Background(), sealRequest(t), testSealConfig(destination), testAttemptLimits(), operations,
		)
		if err != nil || result.WorkspaceRemoved {
			t.Fatalf("seal() = %#v, %v; want published cleanup warning", result, err)
		}
		if entries, readErr := os.ReadDir(observation.workspace); readErr != nil || len(entries) != 0 {
			t.Fatalf("retained workspace = %#v, %v; want empty", entries, readErr)
		}
		if got := readFile(t, destination); string(got) != "pack" {
			t.Fatalf("published bytes = %q, want pack", got)
		}
		t.Cleanup(func() {
			if removeErr := os.Remove(observation.workspace); removeErr != nil {
				t.Errorf("Remove(workspace) error = %v", removeErr)
			}
		})
	})
}

func TestSealRejectsInvalidDestinationBeforeWorkspaceOrCore(t *testing.T) {
	t.Parallel()

	parent := privateOutputDirectory(t)
	for _, destination := range []string{
		"relative.epack",
		filepath.Join(parent, "nested") + "/../evidence.epack",
		string(filepath.Separator),
		filepath.Join(parent, "bad\x00.epack"),
		"/" + strings.Repeat("a", publish.MaxPathBytes),
	} {
		observation := &attemptObservation{}
		_, err := seal(
			context.Background(), sealRequest(t), testSealConfig(destination), testAttemptLimits(),
			fakeAttemptOperations(t, corePlan{}, observation),
		)
		if publish.CodeOf(err) != publish.CodeInvalidPath || observation.workspace != "" {
			t.Fatalf("seal(%q) error = %v, workspace = %q", destination, err, observation.workspace)
		}
	}
}

func TestSealWorkspaceFailureDoesNotExposeDestination(t *testing.T) {
	t.Parallel()

	secret := filepath.Join(t.TempDir(), "missing-parent", "tenant-secret.epack")
	_, err := seal(
		context.Background(), sealRequest(t), testSealConfig(secret), testAttemptLimits(),
		fakeAttemptOperations(t, corePlan{}, &attemptObservation{}),
	)
	if CodeOf(err) != CodeWorkspace || strings.Contains(err.Error(), secret) ||
		strings.Contains(errors.Unwrap(err).Error(), secret) {
		t.Fatalf("seal() exposed destination or wrong code: %v", err)
	}
}

func TestSealRejectsUnsafeDestinationParentsBeforeCore(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		prepare func(*testing.T) (string, func())
	}{
		{
			name: "group or world writable",
			prepare: func(t *testing.T) (string, func()) {
				directory := privateOutputDirectory(t)
				// #nosec G302 -- this test deliberately makes the destination parent unsafe.
				if err := os.Chmod(directory, 0o777); err != nil {
					t.Fatal(err)
				}
				return directory, func() {}
			},
		},
		{
			name: "final symlink",
			prepare: func(t *testing.T) (string, func()) {
				outer := privateOutputDirectory(t)
				target := privateOutputDirectory(t)
				link := filepath.Join(outer, "output-link")
				if err := os.Symlink(target, link); err != nil {
					t.Fatal(err)
				}
				return link, func() { assertNoAttemptDirectories(t, target) }
			},
		},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			parent, assertTarget := test.prepare(t)
			observation := &attemptObservation{}
			destination := filepath.Join(parent, "evidence.epack")
			_, err := seal(
				context.Background(), sealRequest(t), testSealConfig(destination), testAttemptLimits(),
				fakeAttemptOperations(t, corePlan{}, observation),
			)
			if CodeOf(err) != CodeWorkspace || observation.workspace != "" {
				t.Fatalf("seal() error = %v, workspace = %q", err, observation.workspace)
			}
			assertPathAbsent(t, destination)
			assertTarget()
		})
	}
}

func TestSealPreflightsRequestAndMetadataBeforeWorkspaceOrCore(t *testing.T) {
	t.Parallel()

	parent := privateOutputDirectory(t)
	destination := filepath.Join(parent, "evidence.epack")
	for _, test := range []struct {
		name     string
		request  func(*testing.T) Request
		config   func(string) SealConfig
		wantCode Code
		wantCore epackcli.Code
	}{
		{
			name: "artifact request",
			request: func(t *testing.T) Request {
				request := sealRequest(t)
				request.Sources[0].SHA256 = "invalid"
				return request
			},
			config:   testSealConfig,
			wantCode: CodeInvalidRequest,
		},
		{
			name:    "producer metadata",
			request: sealRequest,
			config: func(destination string) SealConfig {
				config := testSealConfig(destination)
				config.Metadata.Stream = "--option-shaped"
				return config
			},
			wantCore: epackcli.CodeInvalidConfig,
		},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			observation := &attemptObservation{}
			_, err := seal(
				context.Background(), test.request(t), test.config(destination), testAttemptLimits(),
				fakeAttemptOperations(t, corePlan{}, observation),
			)
			if CodeOf(err) != test.wantCode || epackcli.CodeOf(err) != test.wantCore ||
				observation.workspace != "" {
				t.Fatalf("seal() error = %v, workspace = %q", err, observation.workspace)
			}
		})
	}
}

func TestProductionAttemptLimitsAreFrozen(t *testing.T) {
	t.Parallel()

	if MaxPackBytes != 536_870_912 || MaxDiagnosticBytes != 65_536 ||
		MaxAttemptDuration != 5*time.Minute || productionAttemptLimits() != (attemptLimits{
		maxPackBytes:       536_870_912,
		maxDiagnosticBytes: 65_536,
		maxDuration:        5 * time.Minute,
	}) {
		t.Fatalf("production attempt limits drifted: %#v", productionAttemptLimits())
	}
}

func fakeAttemptOperations(
	t *testing.T,
	plan corePlan,
	observation *attemptObservation,
) attemptOperations {
	t.Helper()

	operations := productionAttemptOperations()
	operations.newCore = func(ctx context.Context, config epackcli.Config) (coreClient, error) {
		observation.config = config
		observation.workspace = config.WorkingDirectory
		info, err := os.Lstat(config.WorkingDirectory)
		if err != nil {
			t.Fatal(err)
		}
		observation.workspaceMode = info.Mode()
		if plan.factoryError != nil {
			return nil, plan.factoryError
		}
		layout := layoutAt(config.WorkingDirectory)
		return &fakeCore{
			layout: layout,
			build: func(ctx context.Context, metadata epackcli.BuildMetadata) (epackcli.VerifiedPack, error) {
				observation.buildCalls++
				if plan.waitForDone {
					<-ctx.Done()
					return epackcli.VerifiedPack{}, ctx.Err()
				}
				assertAdmittedInputs(t, layout)
				if plan.writePack != nil {
					if err := plan.writePack(layout); err != nil {
						t.Fatal(err)
					}
				} else if err := os.WriteFile(layout.StagingPack, plan.pack, 0o600); err != nil {
					t.Fatal(err)
				}
				if plan.beforeReturn != nil {
					if err := plan.beforeReturn(layout); err != nil {
						t.Fatal(err)
					}
				}
				if plan.buildError != nil {
					return epackcli.VerifiedPack{}, plan.buildError
				}
				path := layout.StagingPack
				if plan.returnedPath != "" {
					path = plan.returnedPath
				}
				return epackcli.VerifiedPack{
					Path:          path,
					Stream:        metadata.Stream,
					PackDigest:    "sha256:" + strings.Repeat("a", 64),
					ArtifactCount: 3,
					Core:          testCoreIdentity(),
				}, nil
			},
		}, nil
	}
	operations.publish = func(staging, destination string) error {
		observation.publishCalls++
		return publish.Publish(staging, destination)
	}
	return operations
}

func concurrentCoreFactory(_ context.Context, config epackcli.Config) (coreClient, error) {
	layout := layoutAt(config.WorkingDirectory)
	return &fakeCore{
		layout: layout,
		build: func(_ context.Context, metadata epackcli.BuildMetadata) (epackcli.VerifiedPack, error) {
			for _, path := range []string{layout.CBOM, layout.OSCAL, layout.Report} {
				if _, err := os.Stat(path); err != nil {
					return epackcli.VerifiedPack{}, errors.New("concurrent admitted input missing")
				}
			}
			if err := os.WriteFile(layout.StagingPack, []byte("pack"), 0o600); err != nil {
				return epackcli.VerifiedPack{}, errors.New("write concurrent staging pack")
			}
			return epackcli.VerifiedPack{
				Path:          layout.StagingPack,
				Stream:        metadata.Stream,
				PackDigest:    "sha256:" + strings.Repeat("a", 64),
				ArtifactCount: 3,
				Core:          testCoreIdentity(),
			}, nil
		},
	}, nil
}

func sealRequest(t *testing.T) Request {
	t.Helper()

	_, request := admissionFixture(t, standardContents())
	return request
}

func testSealConfig(destination string) SealConfig {
	return SealConfig{
		Executable:  "/deployment/epack-core",
		Destination: destination,
		Metadata: epackcli.BuildMetadata{
			Stream:            "breachsafe/evidence",
			QuReddyVersion:    "1.7.0",
			MintOSCALVersion:  "0.1.13",
			BreachSAFEVersion: "dev",
		},
	}
}

func testAttemptLimits() attemptLimits {
	return attemptLimits{maxPackBytes: 64, maxDiagnosticBytes: 32, maxDuration: time.Minute}
}

func testCoreIdentity() epackcli.Identity {
	return epackcli.Identity{
		Version:           "0.3.0",
		Commit:            "878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8",
		BuildDate:         "unknown",
		GoVersion:         "go1.26.0",
		OS:                "darwin",
		Arch:              "arm64",
		ComponentsEnabled: false,
		ArtifactSHA256:    strings.Repeat("b", 64),
		ArtifactSize:      1,
	}
}

func layoutAt(directory string) epackcli.Layout {
	return epackcli.Layout{
		CBOM:        filepath.Join(directory, "qureddy-cbom.cdx.json"),
		OSCAL:       filepath.Join(directory, "qureddy-poam.oscal.json"),
		Report:      filepath.Join(directory, "quantum-readiness.pdf"),
		StagingPack: filepath.Join(directory, "evidence.staging.epack"),
	}
}

func assertAdmittedInputs(t *testing.T, layout epackcli.Layout) {
	t.Helper()

	for path, want := range map[string]string{
		layout.CBOM: "cbom", layout.OSCAL: "oscal", layout.Report: "report",
	} {
		if got := readFile(t, path); string(got) != want {
			t.Fatalf("admitted %s = %q, want %q", filepath.Base(path), got, want)
		}
	}
}

func assertAttemptConfig(
	t *testing.T,
	observation *attemptObservation,
	destinationParent string,
	bounds attemptLimits,
) {
	t.Helper()

	config := observation.config
	if config.Executable != "/deployment/epack-core" ||
		config.MaxStdoutBytes != bounds.maxDiagnosticBytes ||
		config.MaxStderrBytes != bounds.maxDiagnosticBytes ||
		filepath.Dir(config.WorkingDirectory) != destinationParent ||
		!strings.HasPrefix(filepath.Base(config.WorkingDirectory), attemptDirectoryPrefix) {
		t.Fatalf("core config = %#v", config)
	}
	if observation.workspaceMode != os.ModeDir|0o700 {
		t.Fatalf("attempt directory mode = %v; want directory 0700", observation.workspaceMode)
	}
}

func privateOutputDirectory(t *testing.T) string {
	t.Helper()

	directory := t.TempDir()
	// #nosec G302 -- 0700 is the required private test parent mode.
	if err := os.Chmod(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	return directory
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()

	// #nosec G304 -- callers pass fixed paths in test-owned temporary directories.
	value, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	return value
}

func assertPathAbsent(t *testing.T, path string) {
	t.Helper()

	if path == "" {
		return
	}
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("path exists or Lstat failed: %s (%v)", filepath.Base(path), err)
	}
}

func assertNoAttemptDirectories(t *testing.T, parent string) {
	t.Helper()

	matches, err := filepath.Glob(filepath.Join(parent, attemptDirectoryPrefix+"*"))
	if err != nil || len(matches) != 0 {
		t.Fatalf("attempt directories = %#v, %v; want none", matches, err)
	}
}
