// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package epackcli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

const testCommit = "878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8"

func TestNewDoesNotAcceptCallerSelectedIdentity(t *testing.T) {
	t.Parallel()

	setup := newTestSetup(t)
	client, err := New(context.Background(), setup.config)
	if client != nil || CodeOf(err) != CodeIdentity {
		t.Fatalf("New() = %#v, %v; want compiled-pin rejection", client, err)
	}
}

func TestPinnedIdentitiesMatchUpstreamLock(t *testing.T) {
	t.Parallel()

	contents, err := os.ReadFile("../../build/epack-core.lock.json")
	if err != nil {
		t.Fatalf("ReadFile(epack-core.lock.json) error = %v", err)
	}
	var lock struct {
		Version string `json:"version"`
		Source  struct {
			Commit string `json:"commit"`
		} `json:"source"`
		ExpectedVersion struct {
			GoVersion         string `json:"go_version"`
			BuildDate         string `json:"build_date"`
			ComponentsEnabled bool   `json:"components_enabled"`
		} `json:"expected_version"`
		Artifacts []struct {
			GOOS   string `json:"goos"`
			GOARCH string `json:"goarch"`
			Size   int64  `json:"size"`
			SHA256 string `json:"sha256"`
		} `json:"artifacts"`
	}
	if err := json.Unmarshal(contents, &lock); err != nil {
		t.Fatalf("Unmarshal(epack-core.lock.json) error = %v", err)
	}
	if len(lock.Artifacts) != 4 {
		t.Fatalf("locked platform count = %d, want 4", len(lock.Artifacts))
	}
	for _, artifact := range lock.Artifacts {
		got, supported := pinnedIdentity(artifact.GOOS, artifact.GOARCH)
		if !supported {
			t.Fatalf("locked platform %s/%s is not compiled", artifact.GOOS, artifact.GOARCH)
		}
		want := Identity{
			Version:           lock.Version,
			Commit:            lock.Source.Commit,
			BuildDate:         lock.ExpectedVersion.BuildDate,
			GoVersion:         lock.ExpectedVersion.GoVersion,
			OS:                artifact.GOOS,
			Arch:              artifact.GOARCH,
			ComponentsEnabled: lock.ExpectedVersion.ComponentsEnabled,
			ArtifactSHA256:    artifact.SHA256,
			ArtifactSize:      artifact.Size,
		}
		if got != want {
			t.Fatalf("compiled identity for %s/%s = %#v, want %#v", artifact.GOOS, artifact.GOARCH, got, want)
		}
	}
	if _, supported := pinnedIdentity("windows", "amd64"); supported {
		t.Fatal("unsupported windows/amd64 identity was admitted")
	}
}

func TestClientBuildAndVerifyUsesPinnedContract(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)
	writeInputs(t, client.Layout())
	metadata := testMetadata()
	verified, err := client.BuildAndVerify(context.Background(), metadata)
	if err != nil {
		t.Fatalf("BuildAndVerify() error = %v", err)
	}
	if verified.Path != client.Layout().StagingPack || verified.Stream != metadata.Stream ||
		verified.PackDigest != "sha256:"+strings.Repeat("a", 64) || verified.ArtifactCount != 3 ||
		verified.Core != client.expected {
		t.Fatalf("BuildAndVerify() = %#v", verified)
	}

	wantVersion := []string{"version", "--json", "--ci", "--no-color"}
	wantBuild := []string{
		"build", "--json", "--ci", "--no-color", "--quiet", client.Layout().StagingPack,
		"--stream", "breachsafe/evidence",
		"--source", "qureddy:1.7.0",
		"--source", "mint-oscal:0.1.13",
		"--source", "breachsafe-evidence:dev",
		"--file", client.Layout().CBOM + ":" + cbomDestination,
		"--file", client.Layout().OSCAL + ":" + oscalDestination,
		"--file", client.Layout().Report + ":" + reportDestination,
	}
	wantVerify := []string{
		"verify", "--json", "--ci", "--no-color", "--quiet", "--integrity-only", client.Layout().StagingPack,
	}
	for operation, want := range map[string][]string{
		"version": wantVersion,
		"build":   wantBuild,
		"verify":  wantVerify,
	} {
		got := readArguments(t, client.workingDir, operation)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s argv = %#v, want %#v", operation, got, want)
		}
	}
	wantEnvironment := []string{
		"CI=true",
		"HOME=" + client.workingDir,
		"LANG=C",
		"LC_ALL=C",
		"NO_COLOR=1",
		"TMPDIR=" + client.workingDir,
		"TZ=UTC",
		"XDG_CACHE_HOME=" + client.workingDir,
	}
	for _, operation := range []string{"version", "build", "verify"} {
		got := readEnvironment(t, client.workingDir, operation)
		if !reflect.DeepEqual(got, wantEnvironment) {
			t.Fatalf("%s environment = %#v, want %#v", operation, got, wantEnvironment)
		}
	}
}

func TestLayoutRecognizesOnlyItsFixedPrivatePaths(t *testing.T) {
	t.Parallel()

	layout := newTestClient(t).Layout()
	if !layout.IsFixed() {
		t.Fatal("Client.Layout() was not recognized as fixed")
	}
	for _, mutate := range []func(*Layout){
		func(value *Layout) { value.CBOM = filepath.Base(value.CBOM) },
		func(value *Layout) { value.OSCAL += ".attacker" },
		func(value *Layout) { value.Report = value.CBOM },
		func(value *Layout) { value.StagingPack += ".attacker" },
	} {
		mutated := layout
		mutate(&mutated)
		if mutated.IsFixed() {
			t.Fatalf("mutated layout was accepted: %#v", mutated)
		}
	}
}

func TestNewRejectsExecutableIdentityDrift(t *testing.T) {
	t.Parallel()

	setup := newTestSetup(t)
	setup.expected.ArtifactSHA256 = strings.Repeat("0", 64)
	client, err := newWithIdentity(context.Background(), setup.config, setup.expected)
	if client != nil || CodeOf(err) != CodeIdentity {
		t.Fatalf("New() = %#v, %v; want nil, %s", client, err, CodeIdentity)
	}
	if _, statErr := os.Stat(filepath.Join(setup.config.WorkingDirectory, ".helper-version-argv.json")); !os.IsNotExist(statErr) {
		t.Fatalf("version child ran before binary identity passed: %v", statErr)
	}
}

func TestNewRejectsNativeVersionDriftAndMalformedJSON(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name      string
		configure func(*testing.T, *testSetup)
	}{
		{
			name: "identity mismatch",
			configure: func(_ *testing.T, setup *testSetup) {
				setup.expected.Version = "0.3.1"
			},
		},
		{
			name: "malformed JSON",
			configure: func(t *testing.T, setup *testSetup) {
				writeMode(t, setup.config.WorkingDirectory, "malformed-version")
			},
		},
		{
			name: "missing false-valued identity field",
			configure: func(t *testing.T, setup *testSetup) {
				writeMode(t, setup.config.WorkingDirectory, "missing-components-field")
			},
		},
		{
			name: "wrong-case identity field",
			configure: func(t *testing.T, setup *testSetup) {
				writeMode(t, setup.config.WorkingDirectory, "wrong-case-components-field")
			},
		},
		{
			name: "duplicate identity field",
			configure: func(t *testing.T, setup *testSetup) {
				writeMode(t, setup.config.WorkingDirectory, "duplicate-components-field")
			},
		},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			setup := newTestSetup(t)
			test.configure(t, &setup)
			client, err := newWithIdentity(context.Background(), setup.config, setup.expected)
			if client != nil || CodeOf(err) != CodeIdentity {
				t.Fatalf("New() = %#v, %v; want nil, %s", client, err, CodeIdentity)
			}
		})
	}
}

func TestNewRejectsInvalidConfigurationBeforeLaunch(t *testing.T) {
	t.Parallel()

	valid := newTestSetup(t)
	for _, test := range []struct {
		name   string
		mutate func(*Config, *Identity)
		ctx    context.Context
	}{
		{name: "nil context", ctx: nil, mutate: func(*Config, *Identity) {}},
		{name: "relative executable", ctx: context.Background(), mutate: func(config *Config, _ *Identity) { config.Executable = "epack-core" }},
		{name: "relative workspace", ctx: context.Background(), mutate: func(config *Config, _ *Identity) { config.WorkingDirectory = "workspace" }},
		{name: "colon workspace", ctx: context.Background(), mutate: func(config *Config, _ *Identity) { config.WorkingDirectory += ":ambiguous" }},
		{name: "zero stdout", ctx: context.Background(), mutate: func(config *Config, _ *Identity) { config.MaxStdoutBytes = 0 }},
		{name: "zero stderr", ctx: context.Background(), mutate: func(config *Config, _ *Identity) { config.MaxStderrBytes = 0 }},
		{name: "components enabled", ctx: context.Background(), mutate: func(_ *Config, expected *Identity) { expected.ComponentsEnabled = true }},
		{name: "bad digest", ctx: context.Background(), mutate: func(_ *Config, expected *Identity) { expected.ArtifactSHA256 = "sha256:bad" }},
		{name: "bad size", ctx: context.Background(), mutate: func(_ *Config, expected *Identity) { expected.ArtifactSize = 0 }},
		{name: "unsupported OS", ctx: context.Background(), mutate: func(_ *Config, expected *Identity) { expected.OS = "windows" }},
		{name: "unsupported architecture", ctx: context.Background(), mutate: func(_ *Config, expected *Identity) { expected.Arch = "386" }},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			config := valid.config
			expected := valid.expected
			config.WorkingDirectory = privateDirectory(t)
			test.mutate(&config, &expected)
			client, err := newWithIdentity(test.ctx, config, expected)
			if client != nil || CodeOf(err) != CodeInvalidConfig {
				t.Fatalf("New() = %#v, %v; want nil, %s", client, err, CodeInvalidConfig)
			}
		})
	}
}

func TestNewRejectsSymlinkExecutable(t *testing.T) {
	t.Parallel()

	setup := newTestSetup(t)
	link := filepath.Join(privateDirectory(t), "epack-core-link")
	if err := os.Symlink(setup.config.Executable, link); err != nil {
		t.Fatal(err)
	}
	setup.config.Executable = link
	client, err := newWithIdentity(context.Background(), setup.config, setup.expected)
	if client != nil || CodeOf(err) != CodeIdentity {
		t.Fatalf("New() = %#v, %v; want nil, %s", client, err, CodeIdentity)
	}
}

func TestNewRejectsUnsafeExecutableMode(t *testing.T) {
	t.Parallel()

	setup := newTestSetup(t)
	// #nosec G302 -- this test deliberately creates a group-writable executable to prove rejection.
	if err := os.Chmod(setup.config.Executable, 0o775); err != nil {
		t.Fatal(err)
	}
	client, err := newWithIdentity(context.Background(), setup.config, setup.expected)
	if client != nil || CodeOf(err) != CodeIdentity {
		t.Fatalf("New() = %#v, %v; want unsafe-mode rejection", client, err)
	}
	if _, statErr := os.Stat(filepath.Join(setup.config.WorkingDirectory, ".helper-version-argv.json")); !os.IsNotExist(statErr) {
		t.Fatalf("version child ran before executable mode passed: %v", statErr)
	}
}

func TestBuildRechecksExecutableIdentityBeforeLaunch(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)
	writeInputs(t, client.Layout())
	if err := os.Chmod(client.executable, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := client.BuildAndVerify(context.Background(), testMetadata())
	if CodeOf(err) != CodeIdentity {
		t.Fatalf("BuildAndVerify() error = %v, want %s", err, CodeIdentity)
	}
	if _, statErr := os.Stat(filepath.Join(client.workingDir, ".helper-build-argv.json")); !os.IsNotExist(statErr) {
		t.Fatalf("build child launched after identity drift: %v", statErr)
	}
}

func TestRunClassifiesStartFailure(t *testing.T) {
	t.Parallel()

	client := &Client{
		executable:     filepath.Join(privateDirectory(t), "missing-epack-core"),
		workingDir:     privateDirectory(t),
		maxStdoutBytes: 1024,
		maxStderrBytes: 1024,
	}
	_, err := client.run(context.Background(), operationBuild, []string{"build"})
	if CodeOf(err) != CodeStart {
		t.Fatalf("run() error = %v, want %s", err, CodeStart)
	}
}

func TestBuildAndVerifyClassifiesFailuresWithoutErrorTextBranching(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		mode string
		want Code
	}{
		{mode: "build-exit", want: CodeBuild},
		{mode: "verify-exit", want: CodeVerify},
		{mode: "malformed-build", want: CodeProtocol},
		{mode: "missing-output", want: CodeProtocol},
		{mode: "verify-contract", want: CodeProtocol},
		{mode: "verify-extra-field", want: CodeProtocol},
		{mode: "verify-missing-attestation-count", want: CodeProtocol},
		{mode: "verify-missing-pack-digest-error", want: CodeProtocol},
		{mode: "verify-duplicate-attestation-count", want: CodeProtocol},
		{mode: "stderr-overflow", want: CodeBuild},
		{mode: "stderr-secret-overflow", want: CodeBuild},
		{mode: "stdout-overflow", want: CodeOutputLimit},
		{mode: "stdout-redaction-expansion", want: CodeOutputLimit},
	} {
		test := test
		t.Run(test.mode, func(t *testing.T) {
			t.Parallel()

			client := newTestClient(t)
			if test.mode == "stderr-overflow" || test.mode == "stderr-secret-overflow" {
				client.maxStderrBytes = 128
			}
			if test.mode == "stderr-secret-overflow" {
				client.maxStderrBytes = 4
			}
			if test.mode == "stdout-overflow" {
				client.maxStdoutBytes = 128
			}
			if test.mode == "stdout-redaction-expansion" {
				client.maxStdoutBytes = 80
			}
			writeInputs(t, client.Layout())
			writeMode(t, client.workingDir, test.mode)
			_, err := client.BuildAndVerify(context.Background(), testMetadata())
			if CodeOf(err) != test.want {
				t.Fatalf("BuildAndVerify() error = %v, want %s", err, test.want)
			}
			var processError *Error
			if !errors.As(err, &processError) {
				t.Fatalf("error type = %T, want *Error", err)
			}
			if strings.Contains(processError.Error(), client.workingDir) ||
				strings.Contains(processError.Diagnostics.Stderr, client.workingDir) ||
				strings.Contains(processError.Diagnostics.Stderr, client.executable) {
				t.Fatalf("error leaked a redacted path: %#v", processError)
			}
			if test.mode == "stderr-overflow" && !processError.Diagnostics.StderrTruncated {
				t.Fatal("overflowing stderr was not marked truncated")
			}
			if test.mode == "stderr-secret-overflow" &&
				(processError.Diagnostics.Stderr != "<tru" || !processError.Diagnostics.StderrTruncated) {
				t.Fatalf("partial secret escaped raw-output truncation: %#v", processError.Diagnostics)
			}
			if test.mode == "stdout-overflow" && !processError.Diagnostics.StdoutTruncated {
				t.Fatal("overflowing stdout was not marked truncated")
			}
			if test.mode == "stdout-redaction-expansion" &&
				(!processError.Diagnostics.StdoutTruncated || len(processError.Diagnostics.Stdout) > 80) {
				t.Fatalf("redaction-expanded stdout escaped its limit: %#v", processError.Diagnostics)
			}
		})
	}
}

func TestBuildAndVerifyHonorsCancellationAndDeadline(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		newCtx func() (context.Context, context.CancelFunc)
		want   Code
	}{
		{
			name: "deadline",
			newCtx: func() (context.Context, context.CancelFunc) {
				return context.WithTimeout(context.Background(), 100*time.Millisecond)
			},
			want: CodeDeadline,
		},
		{
			name: "canceled",
			newCtx: func() (context.Context, context.CancelFunc) {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				return ctx, cancel
			},
			want: CodeCanceled,
		},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			client := newTestClient(t)
			writeInputs(t, client.Layout())
			writeMode(t, client.workingDir, "cancel")
			ctx, cancel := test.newCtx()
			defer cancel()
			started := time.Now()
			_, err := client.BuildAndVerify(ctx, testMetadata())
			if CodeOf(err) != test.want {
				t.Fatalf("BuildAndVerify() error = %v, want %s", err, test.want)
			}
			if elapsed := time.Since(started); elapsed > 5*time.Second {
				t.Fatalf("canceled child took %s to return", elapsed)
			}
		})
	}
}

func TestBuildAndVerifyRejectsOptionShapedMetadataAndFixedPathProblems(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		prepare func(*testing.T, *Client, *BuildMetadata)
		want    Code
	}{
		{
			name: "option stream",
			prepare: func(_ *testing.T, _ *Client, metadata *BuildMetadata) {
				metadata.Stream = "--force"
			},
			want: CodeInvalidConfig,
		},
		{
			name: "source delimiter",
			prepare: func(_ *testing.T, _ *Client, metadata *BuildMetadata) {
				metadata.QuReddyVersion = "1:2"
			},
			want: CodeInvalidConfig,
		},
		{
			name: "missing input",
			prepare: func(t *testing.T, client *Client, _ *BuildMetadata) {
				if err := os.Remove(client.Layout().OSCAL); err != nil {
					t.Fatal(err)
				}
			},
			want: CodeInvalidConfig,
		},
		{
			name: "symlink input",
			prepare: func(t *testing.T, client *Client, _ *BuildMetadata) {
				if err := os.Remove(client.Layout().Report); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(client.Layout().CBOM, client.Layout().Report); err != nil {
					t.Fatal(err)
				}
			},
			want: CodeInvalidConfig,
		},
		{
			name: "existing staging output",
			prepare: func(t *testing.T, client *Client, _ *BuildMetadata) {
				if err := os.WriteFile(client.Layout().StagingPack, []byte("preserve me"), 0o600); err != nil {
					t.Fatal(err)
				}
			},
			want: CodeBuild,
		},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			client := newTestClient(t)
			writeInputs(t, client.Layout())
			metadata := testMetadata()
			test.prepare(t, client, &metadata)
			_, err := client.BuildAndVerify(context.Background(), metadata)
			if CodeOf(err) != test.want {
				t.Fatalf("BuildAndVerify() error = %v, want %s", err, test.want)
			}
			if _, statErr := os.Stat(filepath.Join(client.workingDir, ".helper-build-argv.json")); !os.IsNotExist(statErr) {
				t.Fatalf("build child launched for rejected input: %v", statErr)
			}
		})
	}
}

func TestCodeOfNonProcessError(t *testing.T) {
	t.Parallel()

	if got := CodeOf(errors.New("ordinary")); got != "" {
		t.Fatalf("CodeOf() = %q, want empty", got)
	}
	cause := errors.New("cause")
	if err := newError(CodeBuild, operationBuild, cause); !errors.Is(err, cause) {
		t.Fatalf("Error did not preserve its cause: %v", err)
	}
}

func TestBoundedBufferConsumesInputAndBoundsStorage(t *testing.T) {
	t.Parallel()

	buffer := &boundedBuffer{limit: 4}
	value := []byte("abcdefgh")
	written, err := buffer.Write(value)
	if err != nil || written != len(value) || string(buffer.bytes) != "abcd" || !buffer.truncated {
		t.Fatalf("Write() = %d, %v; buffer = %#v", written, err, buffer)
	}
	written, err = buffer.Write([]byte("more"))
	if err != nil || written != 4 || string(buffer.bytes) != "abcd" || !buffer.truncated {
		t.Fatalf("second Write() = %d, %v; buffer = %#v", written, err, buffer)
	}
}

func TestRedactionCannotExpandPastDiagnosticLimit(t *testing.T) {
	t.Parallel()

	got, truncated := redact([]byte("aaaa"), 4, "a")
	if got != "<red" || !truncated || len(got) != 4 {
		t.Fatalf("redact() = %q, %t; want four bounded bytes and truncation", got, truncated)
	}
}

func FuzzDecodeVersionResult(f *testing.F) {
	f.Add([]byte(`{"version":"0.3.0","commit":"c","build_date":"d","go_version":"go1","os":"linux","arch":"arm64","components_enabled":false}`))
	f.Add([]byte(`{}`))
	f.Add([]byte(`null`))
	f.Add([]byte(`{"version":"0.3.0"} trailing`))

	f.Fuzz(func(t *testing.T, value []byte) {
		if len(value) > 1<<20 {
			return
		}
		var result versionResult
		_ = decodeStrict(value, &result)
	})
}

func newTestClient(t *testing.T) *Client {
	t.Helper()
	setup := newTestSetup(t)
	client, err := newWithIdentity(context.Background(), setup.config, setup.expected)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return client
}

type testSetup struct {
	config   Config
	expected Identity
}

func newTestSetup(t *testing.T) testSetup {
	t.Helper()
	helper := buildHelper(t)
	info, err := os.Stat(helper)
	if err != nil {
		t.Fatalf("Stat(helper) error = %v", err)
	}
	// #nosec G304 -- helper is an absolute path created in this test's private temporary directory.
	contents, err := os.ReadFile(helper)
	if err != nil {
		t.Fatalf("ReadFile(helper) error = %v", err)
	}
	digest := sha256.Sum256(contents)
	return testSetup{
		config: Config{
			Executable:       helper,
			WorkingDirectory: privateDirectory(t),
			MaxStdoutBytes:   64 << 10,
			MaxStderrBytes:   64 << 10,
		},
		expected: Identity{
			Version:           "0.3.0",
			Commit:            testCommit,
			BuildDate:         "test",
			GoVersion:         runtime.Version(),
			OS:                runtime.GOOS,
			Arch:              runtime.GOARCH,
			ComponentsEnabled: false,
			ArtifactSHA256:    hex.EncodeToString(digest[:]),
			ArtifactSize:      info.Size(),
		},
	}
}

func buildHelper(t *testing.T) string {
	t.Helper()
	directory := privateDirectory(t)
	path := filepath.Join(directory, "epack-core-test-helper")
	goExecutable, err := exec.LookPath("go")
	if err != nil {
		t.Fatalf("LookPath(go) error = %v", err)
	}
	// #nosec G204 -- this test invokes the resolved Go tool with fixed arguments and a private output.
	command := exec.Command(goExecutable, "build", "-trimpath", "-o", path, "./testdata/helper")
	command.Dir = "."
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("build helper: %v\n%s", err, output)
	}
	return path
}

func privateDirectory(t *testing.T) string {
	t.Helper()
	directory := t.TempDir()
	// #nosec G302 -- 0700 is the required private-directory mode, not a regular-file mode.
	if err := os.Chmod(directory, 0o700); err != nil {
		t.Fatalf("Chmod(%s) error = %v", directory, err)
	}
	return directory
}

func writeInputs(t *testing.T, layout Layout) {
	t.Helper()
	for path, value := range map[string][]byte{
		layout.CBOM:   []byte(`{"bomFormat":"CycloneDX"}`),
		layout.OSCAL:  []byte(`{"assessment-results":{}}`),
		layout.Report: []byte("%PDF-1.4\n%%EOF\n"),
	} {
		if err := os.WriteFile(path, value, 0o600); err != nil {
			t.Fatalf("WriteFile(%s) error = %v", path, err)
		}
	}
}

func writeMode(t *testing.T, directory, mode string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(directory, ".helper-mode"), []byte(mode), 0o600); err != nil {
		t.Fatalf("write helper mode: %v", err)
	}
}

func readArguments(t *testing.T, directory, operation string) []string {
	t.Helper()
	// #nosec G304 -- directory and the finite operation name are test-owned values.
	contents, err := os.ReadFile(filepath.Join(directory, ".helper-"+operation+"-argv.json"))
	if err != nil {
		t.Fatalf("read %s argv: %v", operation, err)
	}
	var arguments []string
	if err := json.Unmarshal(contents, &arguments); err != nil {
		t.Fatalf("decode %s argv: %v", operation, err)
	}
	return arguments
}

func readEnvironment(t *testing.T, directory, operation string) []string {
	t.Helper()
	// #nosec G304 -- directory and the finite operation name are test-owned values.
	contents, err := os.ReadFile(filepath.Join(directory, ".helper-"+operation+"-env.json"))
	if err != nil {
		t.Fatalf("read %s environment: %v", operation, err)
	}
	var environment []string
	if err := json.Unmarshal(contents, &environment); err != nil {
		t.Fatalf("decode %s environment: %v", operation, err)
	}
	return environment
}

func testMetadata() BuildMetadata {
	return BuildMetadata{
		Stream:            "breachsafe/evidence",
		QuReddyVersion:    "1.7.0",
		MintOSCALVersion:  "0.1.13",
		BreachSAFEVersion: "dev",
	}
}
