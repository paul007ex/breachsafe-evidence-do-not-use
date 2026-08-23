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
	"unicode/utf8"

	"github.com/paul007ex/breachsafe-evidence/internal/compose"
	"github.com/paul007ex/breachsafe-evidence/internal/epackcli"
	"github.com/paul007ex/breachsafe-evidence/internal/publish"
	"github.com/paul007ex/breachsafe-evidence/internal/version"
)

const (
	sealSchemaVersion = 1
	evidenceStream    = "breachsafe/evidence"
	maxRequestBytes   = 1 << 20
	maxRequestDepth   = 32

	statusPublished = "published"
	statusFailed    = "failed"

	correlationNotClaimed     = "not_claimed"
	correlationCallerAsserted = "caller_asserted"
)

type contractCode string

const (
	codeRequestRead        contractCode = "request_read_failed"
	codeRequestTooLarge    contractCode = "request_too_large"
	codeRequestDepth       contractCode = "request_depth_exceeded"
	codeRequestDuplicate   contractCode = "request_duplicate_field"
	codeRequestInvalidJSON contractCode = "request_invalid_json"
	codeRequestShape       contractCode = "request_invalid_shape"
	codeRequestVersion     contractCode = "request_unsupported_version"
	codeRequestInvalid     contractCode = "request_invalid"
	codeInternal           contractCode = "internal_error"
)

type contractError struct {
	code  contractCode
	cause error
}

func (e *contractError) Error() string {
	return "evidence seal contract: " + string(e.code)
}

func (e *contractError) Unwrap() error {
	return e.cause
}

type sealRequestDocument struct {
	SchemaVersion    int                      `json:"schema_version"`
	Destination      string                   `json:"destination"`
	Artifacts        []sealArtifactDocument   `json:"artifacts"`
	ProducerVersions producerVersionDocument  `json:"producer_versions"`
	Correlation      correlationClaimDocument `json:"correlation"`
}

type sealArtifactDocument struct {
	Role   string `json:"role"`
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type producerVersionDocument struct {
	QuReddy   string `json:"qureddy"`
	MintOSCAL string `json:"mint_oscal"`
}

type correlationClaimDocument struct {
	OSCALToCBOM string `json:"oscal_to_cbom"`
}

type sealInvocation struct {
	request     compose.Request
	destination string
	metadata    epackcli.BuildMetadata
	correlation string
}

type sealReceipt struct {
	SchemaVersion    int                      `json:"schema_version"`
	Status           string                   `json:"status"`
	Stream           string                   `json:"stream"`
	Pack             packReceipt              `json:"pack"`
	Inputs           []inputReceipt           `json:"inputs"`
	InputBytes       int64                    `json:"input_bytes"`
	ArtifactCount    int                      `json:"artifact_count"`
	Correlation      correlationClaimDocument `json:"correlation"`
	BreachSAFE       breachSAFEReceipt        `json:"breachsafe"`
	EpackCore        epackCoreReceipt         `json:"epack_core"`
	WorkspaceRemoved bool                     `json:"workspace_removed"`
}

type packReceipt struct {
	SemanticDigest string `json:"semantic_digest"`
	FileSHA256     string `json:"file_sha256"`
	Bytes          int64  `json:"bytes"`
}

type inputReceipt struct {
	Role   compose.Role `json:"role"`
	SHA256 string       `json:"sha256"`
}

type breachSAFEReceipt struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	GoVersion string `json:"go_version"`
}

type epackCoreReceipt struct {
	Version           string `json:"version"`
	Commit            string `json:"commit"`
	SpecCommit        string `json:"spec_commit"`
	BuildDate         string `json:"build_date"`
	GoVersion         string `json:"go_version"`
	OS                string `json:"os"`
	Arch              string `json:"arch"`
	ComponentsEnabled bool   `json:"components_enabled"`
	ArtifactSHA256    string `json:"artifact_sha256"`
	ArtifactSize      int64  `json:"artifact_size"`
}

type sealFailureDocument struct {
	SchemaVersion int                `json:"schema_version"`
	Status        string             `json:"status"`
	Error         sealFailureReceipt `json:"error"`
}

type contractDocument interface {
	sealReceipt | sealFailureDocument
}

type sealFailureReceipt struct {
	Code  string               `json:"code"`
	Epack *epackFailureReceipt `json:"epack"`
}

type epackFailureReceipt struct {
	Operation   string                 `json:"operation"`
	ExitCode    int                    `json:"exit_code"`
	Diagnostics epackDiagnosticReceipt `json:"diagnostics"`
}

type epackDiagnosticReceipt struct {
	Stdout          string `json:"stdout"`
	Stderr          string `json:"stderr"`
	StdoutTruncated bool   `json:"stdout_truncated"`
	StderrTruncated bool   `json:"stderr_truncated"`
}

// decodeSealRequest bounds and strictly decodes transport schema v1, then maps it immediately to
// the existing composition types. It performs no filesystem access and launches no child.
func decodeSealRequest(reader io.Reader, build version.Info) (sealInvocation, error) {
	if reader == nil {
		return sealInvocation{}, newContractError(codeRequestRead, errors.New("request reader is nil"))
	}
	documentBytes, err := io.ReadAll(io.LimitReader(reader, maxRequestBytes+1))
	if err != nil {
		return sealInvocation{}, newContractError(codeRequestRead, err)
	}
	if len(documentBytes) > maxRequestBytes {
		return sealInvocation{}, newContractError(codeRequestTooLarge, errors.New("request document exceeds limit"))
	}
	if len(documentBytes) == 0 || !utf8.Valid(documentBytes) {
		return sealInvocation{}, newContractError(codeRequestInvalidJSON, errors.New("request is empty or invalid UTF-8"))
	}
	if err := inspectJSON(documentBytes); err != nil {
		return sealInvocation{}, err
	}
	if err := requireExactRequestShape(documentBytes); err != nil {
		return sealInvocation{}, err
	}

	var document sealRequestDocument
	if err := json.Unmarshal(documentBytes, &document); err != nil {
		return sealInvocation{}, newContractError(codeRequestShape, errors.New("decode typed request document"))
	}
	if document.SchemaVersion != sealSchemaVersion {
		return sealInvocation{}, newContractError(codeRequestVersion, errors.New("request schema version is unsupported"))
	}
	if !validCorrelation(document.Correlation.OSCALToCBOM) {
		return sealInvocation{}, newContractError(codeRequestInvalid, errors.New("correlation claim is unsupported"))
	}

	sources := make([]compose.Source, 0, len(document.Artifacts))
	for _, artifact := range document.Artifacts {
		sources = append(sources, compose.Source{
			Role:   compose.Role(artifact.Role),
			Path:   artifact.Path,
			SHA256: artifact.SHA256,
		})
	}
	request := compose.Request{Sources: sources}
	if err := compose.ValidateRequest(request); err != nil {
		return sealInvocation{}, newContractError(codeRequestInvalid, err)
	}
	metadata := epackcli.BuildMetadata{
		Stream:            evidenceStream,
		QuReddyVersion:    document.ProducerVersions.QuReddy,
		MintOSCALVersion:  document.ProducerVersions.MintOSCAL,
		BreachSAFEVersion: build.Version,
	}
	if err := metadata.Validate(); err != nil {
		return sealInvocation{}, newContractError(codeRequestInvalid, err)
	}
	if err := publish.ValidateDestination(document.Destination); err != nil {
		return sealInvocation{}, newContractError(codeRequestInvalid, err)
	}
	return sealInvocation{
		request:     request,
		destination: document.Destination,
		metadata:    metadata,
		correlation: document.Correlation.OSCALToCBOM,
	}, nil
}

func inspectJSON(document []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(document))
	decoder.UseNumber()
	if err := walkJSONValue(decoder, 0); err != nil {
		return err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return newContractError(codeRequestInvalidJSON, errors.New("request contains trailing JSON"))
	}
	return nil
}

func walkJSONValue(decoder *json.Decoder, depth int) error {
	token, err := decoder.Token()
	if err != nil {
		return newContractError(codeRequestInvalidJSON, errors.New("request JSON token is invalid"))
	}
	delimiter, isDelimiter := token.(json.Delim)
	if !isDelimiter {
		return nil
	}
	if delimiter != '{' && delimiter != '[' {
		return newContractError(codeRequestInvalidJSON, errors.New("request JSON value is invalid"))
	}
	depth++
	if depth > maxRequestDepth {
		return newContractError(codeRequestDepth, errors.New("request JSON nesting exceeds limit"))
	}

	fields := make(map[string]struct{})
	for decoder.More() {
		if delimiter == '{' {
			fieldToken, err := decoder.Token()
			if err != nil {
				return newContractError(codeRequestInvalidJSON, errors.New("request JSON field is invalid"))
			}
			field, ok := fieldToken.(string)
			if !ok {
				return newContractError(codeRequestInvalidJSON, errors.New("request JSON field name is invalid"))
			}
			if _, duplicate := fields[field]; duplicate {
				return newContractError(codeRequestDuplicate, errors.New("request JSON field is duplicated"))
			}
			fields[field] = struct{}{}
		}
		if err := walkJSONValue(decoder, depth); err != nil {
			return err
		}
	}
	closing, err := decoder.Token()
	if err != nil {
		return newContractError(codeRequestInvalidJSON, errors.New("request JSON container is not closed"))
	}
	wantClosing := json.Delim('}')
	if delimiter == '[' {
		wantClosing = ']'
	}
	if closing != wantClosing {
		return newContractError(codeRequestInvalidJSON, errors.New("request JSON closing token is invalid"))
	}
	return nil
}

func requireExactRequestShape(document []byte) error {
	top, err := exactObject(document, "schema_version", "destination", "artifacts", "producer_versions", "correlation")
	if err != nil {
		return err
	}
	var artifacts []json.RawMessage
	if err := json.Unmarshal(top["artifacts"], &artifacts); err != nil || artifacts == nil {
		return newContractError(codeRequestShape, errors.New("artifacts must be an array"))
	}
	for _, artifact := range artifacts {
		if _, err := exactObject(artifact, "role", "path", "sha256"); err != nil {
			return err
		}
	}
	if _, err := exactObject(top["producer_versions"], "qureddy", "mint_oscal"); err != nil {
		return err
	}
	if _, err := exactObject(top["correlation"], "oscal_to_cbom"); err != nil {
		return err
	}
	return nil
}

func exactObject(document []byte, required ...string) (map[string]json.RawMessage, error) {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(document, &object); err != nil || object == nil {
		return nil, newContractError(codeRequestShape, errors.New("request value must be an object"))
	}
	if len(object) != len(required) {
		return nil, newContractError(codeRequestShape, errors.New("request object field set is invalid"))
	}
	for _, field := range required {
		if _, found := object[field]; !found {
			return nil, newContractError(codeRequestShape, errors.New("request object field is missing"))
		}
	}
	return object, nil
}

func validCorrelation(value string) bool {
	return value == correlationNotClaimed || value == correlationCallerAsserted
}

func newSealReceipt(invocation sealInvocation, result compose.SealResult, build version.Info) sealReceipt {
	byRole := make(map[compose.Role]string, len(invocation.request.Sources))
	for _, source := range invocation.request.Sources {
		byRole[source.Role] = source.SHA256
	}
	inputs := make([]inputReceipt, 0, 3)
	for _, role := range []compose.Role{compose.RoleCBOM, compose.RoleOSCAL, compose.RolePDF} {
		inputs = append(inputs, inputReceipt{Role: role, SHA256: byRole[role]})
	}
	return sealReceipt{
		SchemaVersion: sealSchemaVersion,
		Status:        statusPublished,
		Stream:        result.Stream,
		Pack: packReceipt{
			SemanticDigest: result.PackDigest,
			FileSHA256:     result.FileSHA256,
			Bytes:          result.PackBytes,
		},
		Inputs:        inputs,
		InputBytes:    result.InputBytes,
		ArtifactCount: result.ArtifactCount,
		Correlation: correlationClaimDocument{
			OSCALToCBOM: invocation.correlation,
		},
		BreachSAFE: breachSAFEReceipt{
			Version:   build.Version,
			Commit:    build.Commit,
			GoVersion: build.GoVersion,
		},
		EpackCore:        receiptCore(result.Core, build.EpackCore),
		WorkspaceRemoved: result.WorkspaceRemoved,
	}
}

func receiptCore(core epackcli.Identity, expected version.EpackCore) epackCoreReceipt {
	return epackCoreReceipt{
		Version:           core.Version,
		Commit:            core.Commit,
		SpecCommit:        expected.SpecCommit,
		BuildDate:         core.BuildDate,
		GoVersion:         core.GoVersion,
		OS:                core.OS,
		Arch:              core.Arch,
		ComponentsEnabled: core.ComponentsEnabled,
		ArtifactSHA256:    core.ArtifactSHA256,
		ArtifactSize:      core.ArtifactSize,
	}
}

func newSealFailure(err error) sealFailureDocument {
	failure := sealFailureDocument{
		SchemaVersion: sealSchemaVersion,
		Status:        statusFailed,
		Error: sealFailureReceipt{
			Code:  stableErrorCode(err),
			Epack: nil,
		},
	}
	var processError *epackcli.Error
	if errors.As(err, &processError) {
		stdout, stdoutTruncated := contractDiagnostic(
			processError.Diagnostics.Stdout,
			processError.Diagnostics.StdoutTruncated,
		)
		stderr, stderrTruncated := contractDiagnostic(
			processError.Diagnostics.Stderr,
			processError.Diagnostics.StderrTruncated,
		)
		failure.Error.Epack = &epackFailureReceipt{
			Operation: string(processError.Operation),
			ExitCode:  processError.ExitCode,
			Diagnostics: epackDiagnosticReceipt{
				Stdout:          stdout,
				Stderr:          stderr,
				StdoutTruncated: stdoutTruncated,
				StderrTruncated: stderrTruncated,
			},
		}
	}
	return failure
}

func contractDiagnostic(value string, alreadyTruncated bool) (string, bool) {
	normalized := strings.ToValidUTF8(value, "\uFFFD")
	changed := normalized != value
	if len(normalized) <= int(compose.MaxDiagnosticBytes) {
		return normalized, alreadyTruncated || changed
	}
	end := int(compose.MaxDiagnosticBytes)
	for end > 0 && !utf8.ValidString(normalized[:end]) {
		end--
	}
	return normalized[:end], true
}

func stableErrorCode(err error) string {
	var transportError *contractError
	if errors.As(err, &transportError) {
		return string(transportError.code)
	}
	if code := compose.CodeOf(err); code != "" {
		return string(code)
	}
	if code := publish.CodeOf(err); code != "" {
		return string(code)
	}
	if code := epackcli.CodeOf(err); code != "" {
		return string(code)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return string(compose.CodeSealDeadline)
	}
	if errors.Is(err, context.Canceled) {
		return string(compose.CodeSealCanceled)
	}
	return string(codeInternal)
}

func writeSealReceipt(writer io.Writer, receipt sealReceipt) error {
	return writeContractJSON(writer, receipt)
}

func writeSealFailure(writer io.Writer, err error) error {
	return writeContractJSON(writer, newSealFailure(err))
}

func writeContractJSON[T contractDocument](writer io.Writer, value T) error {
	if writer == nil {
		return newContractError(codeInternal, errors.New("contract writer is nil"))
	}
	document, err := marshalContractJSON(value)
	if err != nil {
		return newContractError(codeInternal, err)
	}
	if err := writeExact(writer, document); err != nil {
		return newContractError(codeInternal, err)
	}
	return nil
}

func marshalContractJSON[T contractDocument](value T) ([]byte, error) {
	var document bytes.Buffer
	encoder := json.NewEncoder(&document)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, newContractError(codeInternal, err)
	}
	return bytes.Clone(document.Bytes()), nil
}

func newContractError(code contractCode, cause error) *contractError {
	return &contractError{code: code, cause: cause}
}

func contractCodeOf(err error) contractCode {
	var transportError *contractError
	if errors.As(err, &transportError) {
		return transportError.code
	}
	return ""
}
