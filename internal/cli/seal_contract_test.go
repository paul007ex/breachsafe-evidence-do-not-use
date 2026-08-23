// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/paul007ex/breachsafe-evidence/internal/compose"
	"github.com/paul007ex/breachsafe-evidence/internal/epackcli"
	"github.com/paul007ex/breachsafe-evidence/internal/publish"
	"github.com/paul007ex/breachsafe-evidence/internal/version"
)

const (
	cbomHash  = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	oscalHash = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	pdfHash   = "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
)

func TestDecodeSealRequestMapsExactSchemaToCompositionTypes(t *testing.T) {
	t.Parallel()

	document := validSealRequestDocument()
	invocation, err := decodeSealRequest(bytes.NewReader(mustRequestJSON(t, document)), testBuildIdentity())
	if err != nil {
		t.Fatalf("decodeSealRequest() error = %v", err)
	}
	if invocation.destination != "/authorized/output/scan.epack" ||
		invocation.correlation != correlationCallerAsserted {
		t.Fatalf("invocation routing = %#v", invocation)
	}
	wantMetadata := epackcli.BuildMetadata{
		Stream:            evidenceStream,
		QuReddyVersion:    "1.7.0",
		MintOSCALVersion:  "0.1.13",
		BreachSAFEVersion: "1.2.3",
	}
	if invocation.metadata != wantMetadata {
		t.Fatalf("metadata = %#v, want %#v", invocation.metadata, wantMetadata)
	}
	wantSources := []compose.Source{
		{Role: compose.RolePDF, Path: "/authorized/input/report.pdf", SHA256: pdfHash},
		{Role: compose.RoleCBOM, Path: "/authorized/input/cbom.cdx.json", SHA256: cbomHash},
		{Role: compose.RoleOSCAL, Path: "/authorized/input/poam.oscal.json", SHA256: oscalHash},
	}
	if !reflect.DeepEqual(invocation.request.Sources, wantSources) {
		t.Fatalf("sources = %#v, want %#v", invocation.request.Sources, wantSources)
	}
	if document.SchemaVersion != sealSchemaVersion || evidenceStream != "breachsafe/evidence" {
		t.Fatal("frozen schema or stream constant drifted")
	}
}

func TestDecodeSealRequestRejectsNonExactJSONShape(t *testing.T) {
	t.Parallel()

	valid := string(mustRequestJSON(t, validSealRequestDocument()))
	withoutDestination := validSealRequestDocument()
	withoutDestination.Destination = ""
	nullArtifacts := validSealRequestDocument()
	nullArtifacts.Artifacts = nil
	for _, test := range []struct {
		name  string
		input []byte
		want  contractCode
	}{
		{
			name:  "unknown top-level field",
			input: []byte(strings.Replace(valid, `"schema_version":1`, `"schema_version":1,"unknown":true`, 1)),
			want:  codeRequestShape,
		},
		{
			name:  "wrong-case top-level field",
			input: []byte(strings.Replace(valid, `"schema_version"`, `"SCHEMA_VERSION"`, 1)),
			want:  codeRequestShape,
		},
		{
			name:  "omitted top-level field",
			input: []byte(strings.Replace(valid, `"destination":"/authorized/output/scan.epack",`, "", 1)),
			want:  codeRequestShape,
		},
		{
			name:  "duplicate top-level field",
			input: []byte(strings.Replace(valid, `"schema_version":1`, `"schema_version":1,"schema_version":1`, 1)),
			want:  codeRequestDuplicate,
		},
		{
			name:  "unknown artifact field",
			input: []byte(strings.Replace(valid, `"role":"pdf"`, `"role":"pdf","unknown":true`, 1)),
			want:  codeRequestShape,
		},
		{
			name:  "duplicate artifact field",
			input: []byte(strings.Replace(valid, `"role":"pdf"`, `"role":"pdf","role":"pdf"`, 1)),
			want:  codeRequestDuplicate,
		},
		{
			name:  "escaped duplicate artifact field",
			input: []byte(strings.Replace(valid, `"role":"pdf"`, `"role":"pdf","r\u006fle":"pdf"`, 1)),
			want:  codeRequestDuplicate,
		},
		{
			name:  "wrong-case producer field",
			input: []byte(strings.Replace(valid, `"qureddy"`, `"QuReddy"`, 1)),
			want:  codeRequestShape,
		},
		{
			name:  "unknown correlation field",
			input: []byte(strings.Replace(valid, `"oscal_to_cbom":"caller_asserted"`, `"oscal_to_cbom":"caller_asserted","proof":true`, 1)),
			want:  codeRequestShape,
		},
		{
			name:  "typed field mismatch",
			input: []byte(strings.Replace(valid, `"schema_version":1`, `"schema_version":"1"`, 1)),
			want:  codeRequestShape,
		},
		{name: "null artifact array", input: mustRequestJSON(t, nullArtifacts), want: codeRequestShape},
		{
			name: "null producer object",
			input: []byte(strings.Replace(
				valid,
				`"producer_versions":{"qureddy":"1.7.0","mint_oscal":"0.1.13"}`,
				`"producer_versions":null`,
				1,
			)),
			want: codeRequestShape,
		},
		{
			name: "null correlation object",
			input: []byte(strings.Replace(
				valid,
				`"correlation":{"oscal_to_cbom":"caller_asserted"}`,
				`"correlation":null`,
				1,
			)),
			want: codeRequestShape,
		},
		{
			name:  "trailing JSON value",
			input: append([]byte(valid), []byte(` {}`)...),
			want:  codeRequestInvalidJSON,
		},
		{name: "unclosed JSON", input: []byte(`{"schema_version":`), want: codeRequestInvalidJSON},
		{name: "invalid UTF-8", input: []byte{'{', '"', 0xff, '"', ':', '1', '}'}, want: codeRequestInvalidJSON},
		{name: "empty", input: nil, want: codeRequestInvalidJSON},
		{
			name:  "empty required destination",
			input: mustRequestJSON(t, withoutDestination),
			want:  codeRequestInvalid,
		},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			_, err := decodeSealRequest(bytes.NewReader(test.input), testBuildIdentity())
			if contractCodeOf(err) != test.want {
				t.Fatalf("decodeSealRequest() error = %v, want %s", err, test.want)
			}
			if strings.Contains(err.Error(), "/authorized/") {
				t.Fatalf("error exposed request path: %v", err)
			}
		})
	}
}

func TestDecodeSealRequestEnforcesSemanticPolicy(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		mutate func(*sealRequestDocument, *version.Info)
		want   contractCode
	}{
		{
			name: "unsupported schema",
			mutate: func(document *sealRequestDocument, _ *version.Info) {
				document.SchemaVersion = 2
			},
			want: codeRequestVersion,
		},
		{
			name: "favorable correlation overclaim",
			mutate: func(document *sealRequestDocument, _ *version.Info) {
				document.Correlation.OSCALToCBOM = "verified"
			},
			want: codeRequestInvalid,
		},
		{
			name: "duplicate role",
			mutate: func(document *sealRequestDocument, _ *version.Info) {
				document.Artifacts[0].Role = "cbom"
			},
			want: codeRequestInvalid,
		},
		{
			name: "excess artifact count",
			mutate: func(document *sealRequestDocument, _ *version.Info) {
				document.Artifacts = append(document.Artifacts, document.Artifacts[0])
			},
			want: codeRequestInvalid,
		},
		{
			name: "empty artifact array",
			mutate: func(document *sealRequestDocument, _ *version.Info) {
				document.Artifacts = []sealArtifactDocument{}
			},
			want: codeRequestInvalid,
		},
		{
			name: "uppercase digest",
			mutate: func(document *sealRequestDocument, _ *version.Info) {
				document.Artifacts[0].SHA256 = strings.ToUpper(pdfHash)
			},
			want: codeRequestInvalid,
		},
		{
			name: "relative source",
			mutate: func(document *sealRequestDocument, _ *version.Info) {
				document.Artifacts[0].Path = "report.pdf"
			},
			want: codeRequestInvalid,
		},
		{
			name: "relative destination",
			mutate: func(document *sealRequestDocument, _ *version.Info) {
				document.Destination = "scan.epack"
			},
			want: codeRequestInvalid,
		},
		{
			name: "option-shaped producer version",
			mutate: func(document *sealRequestDocument, _ *version.Info) {
				document.ProducerVersions.QuReddy = "--quiet"
			},
			want: codeRequestInvalid,
		},
		{
			name: "unsafe compiled build version",
			mutate: func(_ *sealRequestDocument, build *version.Info) {
				build.Version = "--attacker"
			},
			want: codeRequestInvalid,
		},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			document := validSealRequestDocument()
			build := testBuildIdentity()
			test.mutate(&document, &build)
			_, err := decodeSealRequest(bytes.NewReader(mustRequestJSON(t, document)), build)
			if contractCodeOf(err) != test.want {
				t.Fatalf("decodeSealRequest() error = %v, want %s", err, test.want)
			}
		})
	}

	for _, correlation := range []string{correlationNotClaimed, correlationCallerAsserted} {
		document := validSealRequestDocument()
		document.Correlation.OSCALToCBOM = correlation
		if _, err := decodeSealRequest(bytes.NewReader(mustRequestJSON(t, document)), testBuildIdentity()); err != nil {
			t.Fatalf("correlation %q rejected: %v", correlation, err)
		}
	}
}

func TestDecodeSealRequestEnforcesEncodedAndDepthBoundaries(t *testing.T) {
	t.Parallel()

	exact := bytes.Repeat([]byte{' '}, maxRequestBytes)
	if _, err := decodeSealRequest(bytes.NewReader(exact), testBuildIdentity()); contractCodeOf(err) != codeRequestInvalidJSON {
		t.Fatalf("exact request boundary error = %v, want JSON classification", err)
	}
	over := bytes.NewReader(bytes.Repeat([]byte{' '}, maxRequestBytes+4096))
	if _, err := decodeSealRequest(over, testBuildIdentity()); contractCodeOf(err) != codeRequestTooLarge {
		t.Fatalf("oversized request error = %v, want %s", err, codeRequestTooLarge)
	}
	if consumed := maxRequestBytes + 4096 - over.Len(); consumed != maxRequestBytes+1 {
		t.Fatalf("oversized reader consumed %d bytes, want %d", consumed, maxRequestBytes+1)
	}

	atLimit := nestedJSON(maxRequestDepth)
	if _, err := decodeSealRequest(bytes.NewReader(atLimit), testBuildIdentity()); contractCodeOf(err) != codeRequestShape {
		t.Fatalf("depth %d error = %v, want shape after depth gate", maxRequestDepth, err)
	}
	overLimit := nestedJSON(maxRequestDepth + 1)
	if _, err := decodeSealRequest(bytes.NewReader(overLimit), testBuildIdentity()); contractCodeOf(err) != codeRequestDepth {
		t.Fatalf("depth %d error = %v, want %s", maxRequestDepth+1, err, codeRequestDepth)
	}
}

func TestDecodeSealRequestPreservesReaderFailureAndIgnoresStructuralTextInStrings(t *testing.T) {
	t.Parallel()

	want := errors.New("sentinel read failure /private/path")
	if _, err := decodeSealRequest(errorReader{err: want}, testBuildIdentity()); contractCodeOf(err) != codeRequestRead || !errors.Is(err, want) || strings.Contains(err.Error(), "/private/") {
		t.Fatalf("read failure = %v, want stable wrapping error", err)
	}
	var nilReader io.Reader
	if _, err := decodeSealRequest(nilReader, testBuildIdentity()); contractCodeOf(err) != codeRequestRead {
		t.Fatalf("nil reader error = %v, want %s", err, codeRequestRead)
	}

	document := validSealRequestDocument()
	document.Artifacts[0].Path = "/authorized/input/{[[schema_version]]}.pdf"
	if _, err := decodeSealRequest(bytes.NewReader(mustRequestJSON(t, document)), testBuildIdentity()); err != nil {
		t.Fatalf("structural string content rejected: %v", err)
	}
}

func TestSealReceiptIsDeterministicPathFreeAndTruthful(t *testing.T) {
	t.Parallel()

	invocation := mustInvocation(t)
	build := testBuildIdentity()
	result := testSealResult()
	var output bytes.Buffer
	if err := writeSealReceipt(&output, newSealReceipt(invocation, result, build)); err != nil {
		t.Fatalf("writeSealReceipt() error = %v", err)
	}
	expected := fmt.Sprintf(
		`{"schema_version":1,"status":"published","stream":"breachsafe/evidence",`+
			`"pack":{"semantic_digest":"sha256:%s","file_sha256":"%s","bytes":11210},`+
			`"inputs":[{"role":"cbom","sha256":"%s"},{"role":"oscal","sha256":"%s"},`+
			`{"role":"pdf","sha256":"%s"}],"input_bytes":124137,"artifact_count":3,`+
			`"correlation":{"oscal_to_cbom":"caller_asserted"},`+
			`"breachsafe":{"version":"1.2.3","commit":"0123456789abcdef0123456789abcdef01234567",`+
			`"go_version":"go1.26.6"},"epack_core":{"version":"0.3.0",`+
			`"commit":"878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8",`+
			`"spec_commit":"9b44a84b5fbf23103e0240e148f5678667aa2613","build_date":"unknown",`+
			`"go_version":"go1.26.0","os":"linux","arch":"arm64","components_enabled":false,`+
			`"artifact_sha256":"%s","artifact_size":19726498},"workspace_removed":false}`+"\n",
		strings.Repeat("d", 64), strings.Repeat("e", 64), cbomHash, oscalHash, pdfHash,
		strings.Repeat("f", 64),
	)
	if output.String() != expected {
		t.Fatalf("receipt = %q, want %q", output.String(), expected)
	}
	for _, path := range []string{invocation.destination, "/authorized/input/", ".breachsafe-evidence."} {
		if strings.Contains(output.String(), path) {
			t.Fatalf("receipt exposed path %q: %s", path, output.String())
		}
	}
	if strings.Count(output.String(), `"semantic_digest"`) != 1 ||
		strings.Count(output.String(), `"file_sha256"`) != 1 ||
		strings.Contains(output.String(), `"verified"`) || strings.Contains(output.String(), `"compliant"`) {
		t.Fatalf("receipt conflated evidence claims: %s", output.String())
	}
}

func TestSealFailureUsesPrimaryStableCodeAndBoundedCoreDiagnostics(t *testing.T) {
	t.Parallel()

	coreFailure := &epackcli.Error{
		Code:      epackcli.CodeBuild,
		Operation: epackcli.Operation("build"),
		ExitCode:  9,
		Diagnostics: epackcli.Diagnostics{
			Stdout:          "<redacted>",
			Stderr:          "core failed\n",
			StdoutTruncated: true,
		},
	}
	joined := errors.Join(&compose.Error{Code: compose.CodeSealCleanup}, coreFailure)
	var output bytes.Buffer
	if err := writeSealFailure(&output, joined); err != nil {
		t.Fatalf("writeSealFailure() error = %v", err)
	}
	want := `{"schema_version":1,"status":"failed","error":{"code":"seal_cleanup_failed",` +
		`"epack":{"operation":"build","exit_code":9,"diagnostics":{"stdout":"<redacted>",` +
		`"stderr":"core failed\n","stdout_truncated":true,"stderr_truncated":false}}}}` + "\n"
	if output.String() != want {
		t.Fatalf("failure = %q, want %q", output.String(), want)
	}
	if strings.Contains(output.String(), "evidence pack seal") {
		t.Fatalf("failure encoded raw error text: %s", output.String())
	}

	for _, test := range []struct {
		name string
		err  error
		code string
		core bool
	}{
		{name: "transport", err: newContractError(codeRequestShape, errors.New("secret")), code: string(codeRequestShape)},
		{name: "compose", err: &compose.Error{Code: compose.CodeSource}, code: string(compose.CodeSource)},
		{name: "publish", err: &publish.Error{Code: publish.CodeCollision}, code: string(publish.CodeCollision)},
		{name: "core", err: coreFailure, code: string(epackcli.CodeBuild), core: true},
		{name: "unknown", err: errors.New("/private/unknown"), code: string(codeInternal)},
		{name: "nil", err: nil, code: string(codeInternal)},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			failure := newSealFailure(test.err)
			if failure.Error.Code != test.code || (failure.Error.Epack != nil) != test.core {
				t.Fatalf("newSealFailure() = %#v, want code %q core %t", failure, test.code, test.core)
			}
		})
	}
}

func TestSealFailureDefensivelyReboundsCoreDiagnostics(t *testing.T) {
	t.Parallel()

	failure := newSealFailure(&epackcli.Error{
		Code:      epackcli.CodeProtocol,
		Operation: epackcli.Operation("verify"),
		ExitCode:  -1,
		Diagnostics: epackcli.Diagnostics{
			Stdout: strings.Repeat("\x00", int(compose.MaxDiagnosticBytes)+1),
			Stderr: strings.Repeat("\x00", int(compose.MaxDiagnosticBytes)+1),
		},
	})
	if failure.Error.Epack == nil ||
		len(failure.Error.Epack.Diagnostics.Stdout) != int(compose.MaxDiagnosticBytes) ||
		len(failure.Error.Epack.Diagnostics.Stderr) != int(compose.MaxDiagnosticBytes) ||
		!failure.Error.Epack.Diagnostics.StdoutTruncated ||
		!failure.Error.Epack.Diagnostics.StderrTruncated {
		t.Fatalf("failure diagnostics escaped transport bounds: %#v", failure.Error.Epack)
	}
	var output bytes.Buffer
	if err := writeContractJSON(&output, failure); err != nil {
		t.Fatal(err)
	}
	if output.Len() > maxRequestBytes {
		t.Fatalf("worst-case escaped failure length = %d, want at most %d", output.Len(), maxRequestBytes)
	}
}

func TestContractDiagnosticNormalizesAndTrimsAtUTF8Boundary(t *testing.T) {
	t.Parallel()

	invalid, invalidTruncated := contractDiagnostic(string([]byte{'a', 0xff, 'b'}), false)
	if invalid != "a\uFFFDb" || !invalidTruncated {
		t.Fatalf("invalid diagnostic = %q, %t", invalid, invalidTruncated)
	}
	boundary := strings.Repeat("x", int(compose.MaxDiagnosticBytes)-1) + "€"
	trimmed, boundaryTruncated := contractDiagnostic(boundary, false)
	if len(trimmed) != int(compose.MaxDiagnosticBytes)-1 || !utf8.ValidString(trimmed) ||
		!boundaryTruncated {
		t.Fatalf("boundary diagnostic length/valid/truncated = %d/%t/%t",
			len(trimmed), utf8.ValidString(trimmed), boundaryTruncated)
	}
}

func TestSealFailureWithoutCoreDiagnosticsHasExactNullShape(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	if err := writeSealFailure(&output, &publish.Error{Code: publish.CodeCollision}); err != nil {
		t.Fatal(err)
	}
	want := `{"schema_version":1,"status":"failed","error":{"code":"publish_destination_exists","epack":null}}` + "\n"
	if output.String() != want {
		t.Fatalf("failure = %q, want %q", output.String(), want)
	}
}

func TestContractWritersPreserveFailureWithoutEncodingCause(t *testing.T) {
	t.Parallel()

	want := errors.New("writer failed /private/output")
	for _, write := range []func(io.Writer) error{
		func(writer io.Writer) error {
			return writeSealReceipt(writer, newSealReceipt(mustInvocation(t), testSealResult(), testBuildIdentity()))
		},
		func(writer io.Writer) error {
			return writeSealFailure(writer, errors.New("operation failed"))
		},
	} {
		err := write(contractErrorWriter{err: want})
		if contractCodeOf(err) != codeInternal || !errors.Is(err, want) || strings.Contains(err.Error(), "/private/") {
			t.Fatalf("writer error = %v, want stable wrapping error", err)
		}
	}
	if err := writeSealFailure(nil, errors.New("failure")); contractCodeOf(err) != codeInternal {
		t.Fatalf("nil writer error = %v, want %s", err, codeInternal)
	}
}

func FuzzDecodeSealRequest(f *testing.F) {
	f.Add(string(mustRequestJSON(f, validSealRequestDocument())))
	f.Add(`{"schema_version":1,"schema_version":2}`)
	f.Add(string(nestedJSON(maxRequestDepth + 1)))
	f.Add(`null`)

	f.Fuzz(func(t *testing.T, input string) {
		invocation, err := decodeSealRequest(strings.NewReader(input), testBuildIdentity())
		if err != nil {
			if contractCodeOf(err) == "" || len(err.Error()) > 128 {
				t.Fatalf("unclassified or unbounded error: %v", err)
			}
			return
		}
		if invocation.destination == "" || invocation.metadata.Stream != evidenceStream ||
			len(invocation.request.Sources) != 3 || !validCorrelation(invocation.correlation) {
			t.Fatalf("successful invocation violated contract: %#v", invocation)
		}
	})
}

func validSealRequestDocument() sealRequestDocument {
	return sealRequestDocument{
		SchemaVersion: sealSchemaVersion,
		Destination:   "/authorized/output/scan.epack",
		Artifacts: []sealArtifactDocument{
			{Role: "pdf", Path: "/authorized/input/report.pdf", SHA256: pdfHash},
			{Role: "cbom", Path: "/authorized/input/cbom.cdx.json", SHA256: cbomHash},
			{Role: "oscal", Path: "/authorized/input/poam.oscal.json", SHA256: oscalHash},
		},
		ProducerVersions: producerVersionDocument{QuReddy: "1.7.0", MintOSCAL: "0.1.13"},
		Correlation:      correlationClaimDocument{OSCALToCBOM: correlationCallerAsserted},
	}
}

func mustRequestJSON(t testing.TB, document sealRequestDocument) []byte {
	t.Helper()

	value, err := jsonMarshal(document)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func jsonMarshal(value any) ([]byte, error) {
	var output bytes.Buffer
	encoder := json.NewEncoder(&output)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(output.Bytes(), []byte{'\n'}), nil
}

func testBuildIdentity() version.Info {
	return version.Info{
		SchemaVersion: 1,
		Name:          "breachsafe-evidence",
		Version:       "1.2.3",
		Commit:        "0123456789abcdef0123456789abcdef01234567",
		GoVersion:     "go1.26.6",
		EpackCore: version.EpackCore{
			Version:           "0.3.0",
			Commit:            "878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8",
			SpecCommit:        "9b44a84b5fbf23103e0240e148f5678667aa2613",
			ComponentsEnabled: false,
		},
	}
}

func mustInvocation(t *testing.T) sealInvocation {
	t.Helper()

	invocation, err := decodeSealRequest(
		bytes.NewReader(mustRequestJSON(t, validSealRequestDocument())),
		testBuildIdentity(),
	)
	if err != nil {
		t.Fatal(err)
	}
	return invocation
}

func testSealResult() compose.SealResult {
	return compose.SealResult{
		Stream:           evidenceStream,
		PackDigest:       "sha256:" + strings.Repeat("d", 64),
		FileSHA256:       strings.Repeat("e", 64),
		PackBytes:        11210,
		ArtifactCount:    3,
		InputBytes:       124137,
		WorkspaceRemoved: false,
		Core: epackcli.Identity{
			Version:           "0.3.0",
			Commit:            "878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8",
			BuildDate:         "unknown",
			GoVersion:         "go1.26.0",
			OS:                "linux",
			Arch:              "arm64",
			ComponentsEnabled: false,
			ArtifactSHA256:    strings.Repeat("f", 64),
			ArtifactSize:      19726498,
		},
	}
}

func nestedJSON(depth int) []byte {
	if depth < 1 {
		return []byte(`0`)
	}
	arrays := depth - 1
	return []byte(`{"x":` + strings.Repeat("[", arrays) + `0` + strings.Repeat("]", arrays) + `}`)
}

type errorReader struct {
	err error
}

func (r errorReader) Read([]byte) (int, error) {
	return 0, r.err
}

type contractErrorWriter struct {
	err error
}

func (w contractErrorWriter) Write([]byte) (int, error) {
	return 0, w.err
}
