// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/paul007ex/breachsafe-evidence/internal/compose"
	"github.com/paul007ex/breachsafe-evidence/internal/epackcli"
)

func TestExecuteSealMapsRequestAndWritesPublishedReceipt(t *testing.T) {
	t.Parallel()

	build := testBuildIdentity()
	invocation := mustInvocation(t)
	result := testSealResult()
	config := Config{EpackCoreExecutable: "/bundle/epack-core"}
	var gotRequest compose.Request
	var gotConfig compose.SealConfig
	seal := func(ctx context.Context, request compose.Request, sealConfig compose.SealConfig) (compose.SealResult, error) {
		deadline, ok := ctx.Deadline()
		if !ok || time.Until(deadline) <= 0 || time.Until(deadline) > compose.MaxAttemptDuration {
			t.Fatalf("seal context deadline = %v, %t, want active outer limit", deadline, ok)
		}
		gotRequest = request
		gotConfig = sealConfig
		return result, nil
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := execute(
		context.Background(),
		config,
		[]string{"seal"},
		bytes.NewReader(mustRequestJSON(t, validSealRequestDocument())),
		&stdout,
		&stderr,
		build,
		seal,
	)
	if code != exitOK {
		t.Fatalf("execute() exit = %d, want %d; stderr = %q", code, exitOK, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	if !reflect.DeepEqual(gotRequest, invocation.request) {
		t.Fatalf("seal request = %#v, want %#v", gotRequest, invocation.request)
	}
	wantConfig := compose.SealConfig{
		Executable:  config.EpackCoreExecutable,
		Destination: invocation.destination,
		Metadata:    invocation.metadata,
	}
	if gotConfig != wantConfig {
		t.Fatalf("seal config = %#v, want %#v", gotConfig, wantConfig)
	}
	want, err := marshalContractJSON(newSealReceipt(invocation, result, build))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(stdout.Bytes(), want) {
		t.Fatalf("stdout = %q, want %q", stdout.Bytes(), want)
	}
}

func TestExecuteSealRejectsInvalidRequestBeforeSeal(t *testing.T) {
	t.Parallel()

	called := false
	seal := func(context.Context, compose.Request, compose.SealConfig) (compose.SealResult, error) {
		called = true
		return compose.SealResult{}, nil
	}
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := execute(
		context.Background(),
		Config{},
		[]string{"seal"},
		strings.NewReader(`{}`),
		&stdout,
		&stderr,
		testBuildIdentity(),
		seal,
	)
	if code != exitUsage || called {
		t.Fatalf("execute() exit/called = %d/%t, want %d/false", code, called, exitUsage)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	assertFailureCode(t, stderr.Bytes(), string(codeRequestShape))
}

func TestExecuteSealClassifiesInputReadFailureAsOperational(t *testing.T) {
	t.Parallel()

	want := errors.New("input unavailable")
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := execute(
		context.Background(),
		Config{},
		[]string{"seal"},
		errorReader{err: want},
		&stdout,
		&stderr,
		testBuildIdentity(),
		func(context.Context, compose.Request, compose.SealConfig) (compose.SealResult, error) {
			t.Fatal("seal called after request read failure")
			return compose.SealResult{}, nil
		},
	)
	if code != exitInternal {
		t.Fatalf("execute() exit = %d, want %d", code, exitInternal)
	}
	if stdout.Len() != 0 || strings.Contains(stderr.String(), want.Error()) {
		t.Fatalf("stdout/stderr leaked failure: %q / %q", stdout.String(), stderr.String())
	}
	assertFailureCode(t, stderr.Bytes(), string(codeRequestRead))
}

func TestExecuteSealCancellationInterruptsBlockedDecode(t *testing.T) {
	reader := newHeldReader()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	done := make(chan int, 1)
	go func() {
		done <- Execute(ctx, Config{}, []string{"seal"}, reader, &stdout, &stderr)
	}()

	select {
	case <-reader.started:
	case <-time.After(time.Second):
		t.Fatal("decode worker did not start")
	}
	cancel()
	select {
	case code := <-done:
		if code != exitCanceled {
			t.Fatalf("Execute() exit = %d, want %d", code, exitCanceled)
		}
	case <-time.After(time.Second):
		t.Fatal("Execute() did not return after cancellation")
	}
	close(reader.release)
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	assertFailureCode(t, stderr.Bytes(), string(compose.CodeSealCanceled))
}

func TestExecuteSealExpiredContextDoesNotStartReader(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := Execute(ctx, Config{}, []string{"seal"}, panicReader{}, &stdout, &stderr)
	if code != exitDeadline {
		t.Fatalf("Execute() exit = %d, want %d", code, exitDeadline)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	assertFailureCode(t, stderr.Bytes(), string(compose.CodeSealDeadline))
}

func TestExecuteSealRejectsInvalidCommandConfiguration(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name string
		ctx  context.Context
		seal sealOperation
	}{
		{
			name: "nil context",
			seal: func(context.Context, compose.Request, compose.SealConfig) (compose.SealResult, error) {
				return compose.SealResult{}, nil
			},
		},
		{name: "nil operation", ctx: context.Background()},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			var stdout bytes.Buffer
			var stderr bytes.Buffer
			code := execute(
				test.ctx,
				Config{},
				[]string{"seal"},
				panicReader{},
				&stdout,
				&stderr,
				testBuildIdentity(),
				test.seal,
			)
			if code != exitInternal || stdout.Len() != 0 {
				t.Fatalf("exit/stdout = %d/%q, want %d/empty", code, stdout.String(), exitInternal)
			}
			assertFailureCode(t, stderr.Bytes(), string(codeInternal))
		})
	}
}

func TestSealExitCodePreservesPrimaryClassification(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name string
		err  error
		want int
	}{
		{name: "invalid request", err: newContractError(codeRequestInvalid, errors.New("invalid")), want: exitUsage},
		{name: "read", err: newContractError(codeRequestRead, errors.New("read")), want: exitInternal},
		{name: "admission canceled", err: &compose.Error{Code: compose.CodeCanceled}, want: exitCanceled},
		{name: "seal canceled", err: &compose.Error{Code: compose.CodeSealCanceled}, want: exitCanceled},
		{name: "core canceled", err: &epackcli.Error{Code: epackcli.CodeCanceled}, want: exitCanceled},
		{name: "admission deadline", err: &compose.Error{Code: compose.CodeDeadline}, want: exitDeadline},
		{name: "seal deadline", err: &compose.Error{Code: compose.CodeSealDeadline}, want: exitDeadline},
		{name: "core deadline", err: &epackcli.Error{Code: epackcli.CodeDeadline}, want: exitDeadline},
		{name: "cleanup containing deadline", err: &compose.Error{Code: compose.CodeSealCleanup}, want: exitInternal},
		{name: "unknown", err: errors.New("unknown"), want: exitInternal},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := sealExitCode(test.err); got != test.want {
				t.Fatalf("sealExitCode() = %d, want %d", got, test.want)
			}
		})
	}
}

func TestExecuteSealReplaysPublishedReceiptAfterStdoutFailure(t *testing.T) {
	t.Parallel()

	stdout := &prefixErrorWriter{limit: 11, err: errors.New("stdout unavailable")}
	var stderr bytes.Buffer
	code := executeSuccessfulSeal(t, stdout, &stderr)
	if code != exitDelivery {
		t.Fatalf("execute() exit = %d, want %d", code, exitDelivery)
	}
	if stdout.output.Len() != stdout.limit {
		t.Fatalf("stdout prefix length = %d, want %d", stdout.output.Len(), stdout.limit)
	}
	if !bytes.Equal(stdout.output.Bytes(), stderr.Bytes()[:stdout.limit]) {
		t.Fatalf("stdout prefix = %q, want receipt prefix", stdout.output.Bytes())
	}
	var receipt sealReceipt
	if err := json.Unmarshal(stderr.Bytes(), &receipt); err != nil {
		t.Fatalf("stderr recovery receipt is not JSON: %v", err)
	}
	if receipt.Status != statusPublished || receipt.Pack.FileSHA256 != testSealResult().FileSHA256 {
		t.Fatalf("stderr recovery receipt = %#v, want published result", receipt)
	}
	if strings.Contains(stderr.String(), statusFailed) {
		t.Fatalf("post-commit recovery mislabeled pack failed: %s", stderr.String())
	}
}

func TestExecuteSealDetectsZeroProgressAfterPublication(t *testing.T) {
	t.Parallel()

	var stderr bytes.Buffer
	if code := executeSuccessfulSeal(t, zeroWriter{}, &stderr); code != exitDelivery {
		t.Fatalf("execute() exit = %d, want %d", code, exitDelivery)
	}
	var receipt sealReceipt
	if err := json.Unmarshal(stderr.Bytes(), &receipt); err != nil || receipt.Status != statusPublished {
		t.Fatalf("stderr recovery receipt = %#v, %v", receipt, err)
	}
}

func TestExecuteSealCompletesLegalShortWrites(t *testing.T) {
	t.Parallel()

	stdout := &chunkWriter{chunk: 1}
	var stderr bytes.Buffer
	if code := executeSuccessfulSeal(t, stdout, &stderr); code != exitOK {
		t.Fatalf("execute() exit = %d, want %d; stderr = %q", code, exitOK, stderr.String())
	}
	if stdout.output.Len() < 2 || stdout.calls != stdout.output.Len() {
		t.Fatalf("short-write calls/bytes = %d/%d, want one-byte progress", stdout.calls, stdout.output.Len())
	}
	var receipt sealReceipt
	if err := json.Unmarshal(stdout.output.Bytes(), &receipt); err != nil || receipt.Status != statusPublished {
		t.Fatalf("stdout receipt = %#v, %v", receipt, err)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestExecuteSealInvalidCommandShapeNeverReadsInput(t *testing.T) {
	t.Parallel()

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := Execute(context.Background(), Config{}, []string{"seal", "extra"}, panicReader{}, &stdout, &stderr)
	if code != exitUsage || stdout.Len() != 0 || stderr.String() != usageError {
		t.Fatalf("exit/stdout/stderr = %d/%q/%q", code, stdout.String(), stderr.String())
	}
}

func executeSuccessfulSeal(t *testing.T, stdout io.Writer, stderr io.Writer) int {
	t.Helper()
	return execute(
		context.Background(),
		Config{EpackCoreExecutable: "/bundle/epack-core"},
		[]string{"seal"},
		bytes.NewReader(mustRequestJSON(t, validSealRequestDocument())),
		stdout,
		stderr,
		testBuildIdentity(),
		func(context.Context, compose.Request, compose.SealConfig) (compose.SealResult, error) {
			return testSealResult(), nil
		},
	)
}

func assertFailureCode(t *testing.T, document []byte, want string) {
	t.Helper()
	var failure sealFailureDocument
	if err := json.Unmarshal(document, &failure); err != nil {
		t.Fatalf("failure document is not JSON: %v; value = %q", err, document)
	}
	if failure.Status != statusFailed || failure.Error.Code != want {
		t.Fatalf("failure = %#v, want status/code %q/%q", failure, statusFailed, want)
	}
}

type heldReader struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func newHeldReader() *heldReader {
	return &heldReader{started: make(chan struct{}), release: make(chan struct{})}
}

func (reader *heldReader) Read([]byte) (int, error) {
	reader.once.Do(func() { close(reader.started) })
	<-reader.release
	return 0, io.EOF
}

type panicReader struct{}

func (panicReader) Read([]byte) (int, error) {
	panic("unexpected read")
}

type prefixErrorWriter struct {
	limit  int
	err    error
	output bytes.Buffer
}

func (writer *prefixErrorWriter) Write(value []byte) (int, error) {
	limit := min(writer.limit, len(value))
	_, _ = writer.output.Write(value[:limit])
	return limit, writer.err
}

type zeroWriter struct{}

func (zeroWriter) Write([]byte) (int, error) {
	return 0, nil
}

type chunkWriter struct {
	chunk  int
	calls  int
	output bytes.Buffer
}

func (writer *chunkWriter) Write(value []byte) (int, error) {
	writer.calls++
	length := min(writer.chunk, len(value))
	_, _ = writer.output.Write(value[:length])
	return length, nil
}
