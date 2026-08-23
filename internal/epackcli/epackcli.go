// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package epackcli contains the fixed, no-shell compatibility seam for the pinned official
// components-disabled ePack core executable. It does not implement Evidence Pack mechanics.
package epackcli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf8"
)

const (
	cbomInputName   = "qureddy-cbom.cdx.json"
	oscalInputName  = "qureddy-poam.oscal.json"
	reportInputName = "quantum-readiness.pdf"
	stagingPackName = "evidence.staging.epack"

	cbomDestination   = "artifacts/breachsafe/acquisition/qureddy-cbom.cdx.json"
	oscalDestination  = "artifacts/breachsafe/assessment/qureddy-poam.oscal.json"
	reportDestination = "artifacts/breachsafe/assessment/quantum-readiness.pdf"
)

// Identity is the exact approved native identity expected from the configured executable.
// ArtifactSHA256 and ArtifactSize refer to the platform release binary, not an Evidence Pack.
type Identity struct {
	Version           string
	Commit            string
	BuildDate         string
	GoVersion         string
	OS                string
	Arch              string
	ComponentsEnabled bool
	ArtifactSHA256    string
	ArtifactSize      int64
}

// Config contains only deployment-owned process configuration. Limits have no production
// defaults; the accepted admission policy must provide them explicitly.
type Config struct {
	Executable       string
	WorkingDirectory string
	MaxStdoutBytes   int64
	MaxStderrBytes   int64
}

// BuildMetadata supplies non-path manifest metadata for the three fixed M0 artifact roles. Source
// versions are self-declared metadata, not authenticated identities or derivation proof.
type BuildMetadata struct {
	Stream            string
	QuReddyVersion    string
	MintOSCALVersion  string
	BreachSAFEVersion string
}

// Validate checks the fixed build metadata contract without accessing the filesystem or launching
// the official core. BuildAndVerify repeats this check before every build.
func (m BuildMetadata) Validate() error {
	return validateMetadata(m)
}

// Layout is the coordinator-owned private workspace layout consumed by Client.
type Layout struct {
	CBOM        string
	OSCAL       string
	Report      string
	StagingPack string
}

// VerifiedPack is the structured result of official-core build followed by integrity verification.
type VerifiedPack struct {
	Path          string
	Stream        string
	PackDigest    string
	ArtifactCount int
	Core          Identity
}

// Client invokes only the pinned version, build, and integrity-verify command shapes.
type Client struct {
	executable     string
	workingDir     string
	expected       Identity
	maxStdoutBytes int64
	maxStderrBytes int64
}

type versionResult struct {
	Version           string `json:"version"`
	Commit            string `json:"commit"`
	BuildDate         string `json:"build_date"`
	GoVersion         string `json:"go_version"`
	OS                string `json:"os"`
	Arch              string `json:"arch"`
	ComponentsEnabled *bool  `json:"components_enabled"`
}

type buildResult struct {
	Path   string `json:"path"`
	Stream string `json:"stream"`
}

type verifyResult struct {
	Verified          bool            `json:"verified"`
	Stream            string          `json:"stream"`
	PackDigest        string          `json:"pack_digest"`
	ArtifactCount     int             `json:"artifact_count"`
	AttestationCount  *int            `json:"attestation_count"`
	Attestations      json.RawMessage `json:"attestations"`
	ArtifactErrors    json.RawMessage `json:"artifact_errors"`
	PackDigestError   *string         `json:"pack_digest_error"`
	AttestationErrors json.RawMessage `json:"attestation_errors"`
	EmbeddedErrors    json.RawMessage `json:"embedded_errors"`
}

type processOutput struct {
	stdout      []byte
	diagnostics Diagnostics
}

// New admits only the current platform's compiled release pin, validates the deployment
// configuration, verifies the executable bytes, and discovers its exact native identity.
func New(ctx context.Context, config Config) (*Client, error) {
	expected, supported := pinnedIdentity(runtime.GOOS, runtime.GOARCH)
	if !supported {
		return nil, newError(CodeInvalidConfig, operationConfigure, errors.New("current platform is unsupported"))
	}
	return newWithIdentity(ctx, config, expected)
}

func newWithIdentity(ctx context.Context, config Config, expected Identity) (*Client, error) {
	if err := validateConfig(ctx, config, expected); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, contextError(operationVersion, err, Diagnostics{})
	}
	if err := verifyExecutable(config.Executable, expected, operationConfigure); err != nil {
		return nil, err
	}

	client := &Client{
		executable:     filepath.Clean(config.Executable),
		workingDir:     filepath.Clean(config.WorkingDirectory),
		expected:       expected,
		maxStdoutBytes: config.MaxStdoutBytes,
		maxStderrBytes: config.MaxStderrBytes,
	}
	output, err := client.run(ctx, operationVersion, []string{"version", "--json", "--ci", "--no-color"})
	if err != nil {
		return nil, err
	}
	var discovered versionResult
	if err := decodeStrict(output.stdout, &discovered); err != nil {
		return nil, errorWithDiagnostics(CodeIdentity, operationVersion, err, output.diagnostics)
	}
	if !identityMatches(discovered, expected) {
		return nil, errorWithDiagnostics(
			CodeIdentity,
			operationVersion,
			errors.New("native identity did not match approved configuration"),
			output.diagnostics,
		)
	}
	return client, nil
}

// Layout returns the fixed private input names and staging output path. Callers may populate these
// paths only with coordinator-owned copies; caller paths never enter ePack argv.
func (c *Client) Layout() Layout {
	return fixedLayout(c.workingDir)
}

// IsFixed reports whether the layout contains only the fixed paths derived from its private input
// directory. It lets the composition gate reject any layout that diverges from that path contract.
func (l Layout) IsFixed() bool {
	if !filepath.IsAbs(l.CBOM) {
		return false
	}
	return l == fixedLayout(filepath.Dir(l.CBOM))
}

func fixedLayout(workingDir string) Layout {
	return Layout{
		CBOM:        filepath.Join(workingDir, cbomInputName),
		OSCAL:       filepath.Join(workingDir, oscalInputName),
		Report:      filepath.Join(workingDir, reportInputName),
		StagingPack: filepath.Join(workingDir, stagingPackName),
	}
}

// BuildAndVerify builds the fixed three-artifact M0 pack and then requires the same approved core
// to pass integrity verification. It never publishes or overwrites an output.
func (c *Client) BuildAndVerify(ctx context.Context, metadata BuildMetadata) (VerifiedPack, error) {
	if ctx == nil {
		return VerifiedPack{}, newError(CodeInvalidConfig, operationBuild, errors.New("nil context"))
	}
	if err := ctx.Err(); err != nil {
		return VerifiedPack{}, contextError(operationBuild, err, Diagnostics{})
	}
	if err := metadata.Validate(); err != nil {
		return VerifiedPack{}, err
	}
	if err := verifyExecutable(c.executable, c.expected, operationBuild); err != nil {
		return VerifiedPack{}, err
	}
	layout := c.Layout()
	for _, path := range []string{layout.CBOM, layout.OSCAL, layout.Report} {
		if err := requireRegularFile(path); err != nil {
			return VerifiedPack{}, newError(CodeInvalidConfig, operationBuild, err)
		}
	}
	if _, err := os.Lstat(layout.StagingPack); err == nil {
		return VerifiedPack{}, newError(CodeBuild, operationBuild, errors.New("staging output already exists"))
	} else if !os.IsNotExist(err) {
		return VerifiedPack{}, newError(CodeBuild, operationBuild, fmt.Errorf("inspect staging output: %w", err))
	}

	buildOutput, err := c.run(ctx, operationBuild, c.buildArguments(metadata))
	if err != nil {
		return VerifiedPack{}, err
	}
	var built buildResult
	if err := decodeStrict(buildOutput.stdout, &built); err != nil {
		return VerifiedPack{}, errorWithDiagnostics(CodeProtocol, operationBuild, err, buildOutput.diagnostics)
	}
	if built.Path != layout.StagingPack || built.Stream != metadata.Stream {
		return VerifiedPack{}, errorWithDiagnostics(
			CodeProtocol,
			operationBuild,
			errors.New("build result did not match request"),
			buildOutput.diagnostics,
		)
	}
	if err := requireRegularFile(layout.StagingPack); err != nil {
		return VerifiedPack{}, errorWithDiagnostics(CodeProtocol, operationBuild, err, buildOutput.diagnostics)
	}
	if err := ctx.Err(); err != nil {
		return VerifiedPack{}, contextError(operationVerify, err, buildOutput.diagnostics)
	}
	if err := verifyExecutable(c.executable, c.expected, operationVerify); err != nil {
		return VerifiedPack{}, err
	}

	verifyOutput, err := c.run(ctx, operationVerify, []string{
		"verify", "--json", "--ci", "--no-color", "--quiet", "--integrity-only", layout.StagingPack,
	})
	if err != nil {
		return VerifiedPack{}, err
	}
	var verified verifyResult
	if err := decodeStrict(verifyOutput.stdout, &verified); err != nil {
		return VerifiedPack{}, errorWithDiagnostics(CodeProtocol, operationVerify, err, verifyOutput.diagnostics)
	}
	if err := validateVerifyResult(verified, metadata.Stream); err != nil {
		return VerifiedPack{}, errorWithDiagnostics(CodeProtocol, operationVerify, err, verifyOutput.diagnostics)
	}

	return VerifiedPack{
		Path:          layout.StagingPack,
		Stream:        verified.Stream,
		PackDigest:    verified.PackDigest,
		ArtifactCount: verified.ArtifactCount,
		Core:          c.expected,
	}, nil
}

func (c *Client) buildArguments(metadata BuildMetadata) []string {
	layout := c.Layout()
	return []string{
		"build", "--json", "--ci", "--no-color", "--quiet", layout.StagingPack,
		"--stream", metadata.Stream,
		"--source", "qureddy:" + metadata.QuReddyVersion,
		"--source", "mint-oscal:" + metadata.MintOSCALVersion,
		"--source", "breachsafe-evidence:" + metadata.BreachSAFEVersion,
		"--file", layout.CBOM + ":" + cbomDestination,
		"--file", layout.OSCAL + ":" + oscalDestination,
		"--file", layout.Report + ":" + reportDestination,
	}
}

func (c *Client) run(ctx context.Context, operation Operation, arguments []string) (processOutput, error) {
	if ctx == nil {
		return processOutput{}, newError(CodeInvalidConfig, operation, errors.New("nil context"))
	}
	if err := ctx.Err(); err != nil {
		return processOutput{}, contextError(operation, err, Diagnostics{})
	}

	stdout := &boundedBuffer{limit: c.maxStdoutBytes}
	stderr := &boundedBuffer{limit: c.maxStderrBytes}
	// #nosec G204 -- the executable is absolute and digest-checked; argv is built only by the
	// fixed version/build/verify methods, with no shell or caller-controlled option positions.
	command := exec.CommandContext(ctx, c.executable, arguments...)
	command.Dir = c.workingDir
	command.Env = []string{
		"CI=true",
		"HOME=" + c.workingDir,
		"LANG=C",
		"LC_ALL=C",
		"NO_COLOR=1",
		"TMPDIR=" + c.workingDir,
		"TZ=UTC",
		"XDG_CACHE_HOME=" + c.workingDir,
	}
	command.Stdout = stdout
	command.Stderr = stderr
	err := command.Run()
	redactedStdout, stdoutDiagnosticTruncated := boundedDiagnostic(
		stdout.bytes,
		c.maxStdoutBytes,
		stdout.truncated,
		c.redactionValues(arguments)...,
	)
	redactedStderr, stderrDiagnosticTruncated := boundedDiagnostic(
		stderr.bytes,
		c.maxStderrBytes,
		stderr.truncated,
		c.redactionValues(arguments)...,
	)
	diagnostics := Diagnostics{
		Stdout:          redactedStdout,
		Stderr:          redactedStderr,
		StdoutTruncated: stdoutDiagnosticTruncated,
		StderrTruncated: stderrDiagnosticTruncated,
	}
	output := processOutput{stdout: bytes.Clone(stdout.bytes), diagnostics: diagnostics}

	if contextErr := ctx.Err(); contextErr != nil {
		return output, contextError(operation, contextErr, diagnostics)
	}
	if err != nil {
		var exitError *exec.ExitError
		if errors.As(err, &exitError) {
			classified := newError(exitCode(operation), operation, err)
			classified.ExitCode = exitError.ExitCode()
			classified.Diagnostics = diagnostics
			return output, classified
		}
		classified := newError(CodeStart, operation, err)
		classified.Diagnostics = diagnostics
		return output, classified
	}
	if diagnostics.StdoutTruncated || diagnostics.StderrTruncated {
		classified := newError(CodeOutputLimit, operation, errors.New("child output exceeded configured limit"))
		classified.Diagnostics = diagnostics
		return output, classified
	}
	return output, nil
}

func (c *Client) redactionValues(arguments []string) []string {
	values := []string{c.executable, c.workingDir}
	values = append(values, arguments...)
	return values
}

func validateConfig(ctx context.Context, config Config, expected Identity) error {
	if ctx == nil {
		return newError(CodeInvalidConfig, operationConfigure, errors.New("nil context"))
	}
	if !filepath.IsAbs(config.Executable) || !filepath.IsAbs(config.WorkingDirectory) ||
		strings.ContainsRune(config.Executable, '\x00') || strings.ContainsRune(config.WorkingDirectory, '\x00') ||
		strings.Contains(config.WorkingDirectory, ":") {
		return newError(CodeInvalidConfig, operationConfigure, errors.New("paths must be absolute and unambiguous"))
	}
	if config.MaxStdoutBytes < 1 || config.MaxStderrBytes < 1 ||
		config.MaxStdoutBytes > int64(maxInt()) || config.MaxStderrBytes > int64(maxInt()) {
		return newError(CodeInvalidConfig, operationConfigure, errors.New("diagnostic limits must fit memory indexing"))
	}
	if err := requirePrivateDirectory(config.WorkingDirectory); err != nil {
		return newError(CodeInvalidConfig, operationConfigure, err)
	}
	if expected.Version == "" || expected.Commit == "" || expected.BuildDate == "" ||
		expected.GoVersion == "" || expected.OS == "" || expected.Arch == "" ||
		expected.ComponentsEnabled || expected.ArtifactSize < 1 || !validSHA256(expected.ArtifactSHA256) {
		return newError(CodeInvalidConfig, operationConfigure, errors.New("approved identity is incomplete or unsafe"))
	}
	if (expected.OS != "darwin" && expected.OS != "linux") ||
		(expected.Arch != "amd64" && expected.Arch != "arm64") {
		return newError(CodeInvalidConfig, operationConfigure, errors.New("approved platform is unsupported"))
	}
	return nil
}

func verifyExecutable(path string, expected Identity, operation Operation) error {
	path = filepath.Clean(path)
	linkInfo, err := os.Lstat(path)
	if err != nil {
		return newError(CodeIdentity, operation, fmt.Errorf("inspect executable: %w", err))
	}
	if linkInfo.Mode()&os.ModeSymlink != 0 {
		return newError(CodeIdentity, operation, errors.New("executable must not be a symlink"))
	}
	file, err := os.Open(path)
	if err != nil {
		return newError(CodeIdentity, operation, fmt.Errorf("open executable: %w", err))
	}
	info, statErr := file.Stat()
	if statErr != nil {
		_ = file.Close()
		return newError(CodeIdentity, operation, fmt.Errorf("stat executable: %w", statErr))
	}
	permissions := info.Mode().Perm()
	unsafeMode := info.Mode()&(os.ModeSetuid|os.ModeSetgid|os.ModeSticky) != 0
	if !info.Mode().IsRegular() || permissions&0o100 == 0 || permissions&0o022 != 0 || unsafeMode ||
		info.Size() != expected.ArtifactSize {
		_ = file.Close()
		return newError(CodeIdentity, operation, errors.New("executable type, safe mode, or size did not match approved artifact"))
	}
	hash := sha256.New()
	_, copyErr := io.Copy(hash, file)
	closeErr := file.Close()
	if copyErr != nil {
		return newError(CodeIdentity, operation, fmt.Errorf("hash executable: %w", copyErr))
	}
	if closeErr != nil {
		return newError(CodeIdentity, operation, fmt.Errorf("close executable: %w", closeErr))
	}
	if hex.EncodeToString(hash.Sum(nil)) != expected.ArtifactSHA256 {
		return newError(CodeIdentity, operation, errors.New("executable digest did not match approved artifact"))
	}
	return nil
}

func requirePrivateDirectory(path string) error {
	info, err := os.Lstat(filepath.Clean(path))
	if err != nil {
		return fmt.Errorf("inspect working directory: %w", err)
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm()&0o077 != 0 {
		return errors.New("working directory must be a private non-symlink directory")
	}
	return nil
}

func requireRegularFile(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("inspect fixed artifact: %w", err)
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 || info.Size() < 1 {
		return errors.New("fixed artifact must be a non-empty regular file")
	}
	return nil
}

func validateMetadata(metadata BuildMetadata) error {
	if err := validateValue("stream", metadata.Stream, true); err != nil {
		return newError(CodeInvalidConfig, operationBuild, err)
	}
	for _, version := range []string{
		metadata.QuReddyVersion,
		metadata.MintOSCALVersion,
		metadata.BreachSAFEVersion,
	} {
		if err := validateValue("source version", version, false); err != nil {
			return newError(CodeInvalidConfig, operationBuild, err)
		}
	}
	return nil
}

func validateValue(name, value string, allowSlash bool) error {
	if value == "" || strings.HasPrefix(value, "-") {
		return fmt.Errorf("%s is empty or option-shaped", name)
	}
	for _, character := range value {
		if character < 0x21 || character == 0x7f || character == ':' || (!allowSlash && character == '/') {
			return fmt.Errorf("%s contains an unsupported character", name)
		}
	}
	return nil
}

func identityMatches(discovered versionResult, expected Identity) bool {
	return discovered.Version == expected.Version && discovered.Commit == expected.Commit &&
		discovered.BuildDate == expected.BuildDate && discovered.GoVersion == expected.GoVersion &&
		discovered.OS == expected.OS && discovered.Arch == expected.Arch &&
		discovered.ComponentsEnabled != nil &&
		*discovered.ComponentsEnabled == expected.ComponentsEnabled
}

func validateVerifyResult(result verifyResult, stream string) error {
	if !result.Verified || result.Stream != stream || result.ArtifactCount != 3 ||
		result.AttestationCount == nil || *result.AttestationCount != 0 ||
		result.PackDigestError == nil || *result.PackDigestError != "" || !validPackDigest(result.PackDigest) ||
		!isJSONNull(result.Attestations) || !isJSONNull(result.ArtifactErrors) ||
		!isJSONNull(result.AttestationErrors) || !isJSONNull(result.EmbeddedErrors) {
		return errors.New("integrity verification result violated the pinned v0.3.0 contract")
	}
	return nil
}

func decodeStrict(value []byte, destination any) error {
	if !utf8.Valid(value) {
		return errors.New("child JSON was not valid UTF-8")
	}
	expected, err := expectedJSONFields(destination)
	if err != nil {
		return err
	}
	if err := requireExactObjectFields(value, expected); err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(value))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return fmt.Errorf("decode child JSON: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return errors.New("child JSON contained trailing data")
	}
	return nil
}

func expectedJSONFields(destination any) ([]string, error) {
	switch destination.(type) {
	case *versionResult:
		return []string{
			"version", "commit", "build_date", "go_version", "os", "arch", "components_enabled",
		}, nil
	case *buildResult:
		return []string{"path", "stream"}, nil
	case *verifyResult:
		return []string{
			"verified", "stream", "pack_digest", "artifact_count", "attestation_count",
			"attestations", "artifact_errors", "pack_digest_error", "attestation_errors",
			"embedded_errors",
		}, nil
	default:
		return nil, errors.New("unsupported child JSON result type")
	}
}

func requireExactObjectFields(value []byte, expected []string) error {
	expectedSet := make(map[string]struct{}, len(expected))
	for _, field := range expected {
		expectedSet[field] = struct{}{}
	}
	seen := make(map[string]struct{}, len(expected))
	decoder := json.NewDecoder(bytes.NewReader(value))
	opening, err := decoder.Token()
	if err != nil {
		return fmt.Errorf("decode child JSON object: %w", err)
	}
	if delimiter, ok := opening.(json.Delim); !ok || delimiter != '{' {
		return errors.New("child JSON result was not an object")
	}
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return fmt.Errorf("decode child JSON field: %w", err)
		}
		field, ok := token.(string)
		if !ok {
			return errors.New("child JSON object contained a non-string field name")
		}
		if _, allowed := expectedSet[field]; !allowed {
			return errors.New("child JSON object contained an unexpected field")
		}
		if _, duplicate := seen[field]; duplicate {
			return errors.New("child JSON object contained a duplicate field")
		}
		seen[field] = struct{}{}
		var discarded json.RawMessage
		if err := decoder.Decode(&discarded); err != nil {
			return fmt.Errorf("decode child JSON field value: %w", err)
		}
	}
	closing, err := decoder.Token()
	if err != nil {
		return fmt.Errorf("decode child JSON object close: %w", err)
	}
	if delimiter, ok := closing.(json.Delim); !ok || delimiter != '}' {
		return errors.New("child JSON object was not closed")
	}
	if len(seen) != len(expectedSet) {
		return errors.New("child JSON object omitted a required field")
	}
	return nil
}

func validSHA256(value string) bool {
	if len(value) != sha256.Size*2 || strings.ToLower(value) != value {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func validPackDigest(value string) bool {
	return strings.HasPrefix(value, "sha256:") && validSHA256(strings.TrimPrefix(value, "sha256:"))
}

func isJSONNull(value json.RawMessage) bool {
	return bytes.Equal(bytes.TrimSpace(value), []byte("null"))
}

func contextError(operation Operation, err error, diagnostics Diagnostics) *Error {
	code := CodeCanceled
	if errors.Is(err, context.DeadlineExceeded) {
		code = CodeDeadline
	}
	classified := newError(code, operation, err)
	classified.Diagnostics = diagnostics
	return classified
}

func exitCode(operation Operation) Code {
	switch operation {
	case operationBuild:
		return CodeBuild
	case operationVerify:
		return CodeVerify
	default:
		return CodeIdentity
	}
}

func maxInt() int {
	return int(^uint(0) >> 1)
}
