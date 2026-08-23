// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package cli

import (
	"context"
	"errors"
	"io"

	"github.com/paul007ex/breachsafe-evidence/internal/compose"
	"github.com/paul007ex/breachsafe-evidence/internal/epackcli"
	"github.com/paul007ex/breachsafe-evidence/internal/version"
)

type decodeResult struct {
	invocation sealInvocation
	err        error
}

func executeSeal(
	ctx context.Context,
	config Config,
	stdin io.Reader,
	stdout io.Writer,
	stderr io.Writer,
	build version.Info,
	seal sealOperation,
) int {
	if ctx == nil || seal == nil {
		return finishSealFailure(stderr, newContractError(codeInternal, errors.New("seal command configuration is invalid")))
	}
	commandContext, cancel := context.WithTimeout(ctx, compose.MaxAttemptDuration)
	defer cancel()

	invocation, err := decodeSealRequestContext(commandContext, stdin, build)
	if err != nil {
		return finishSealFailure(stderr, err)
	}
	result, err := seal(commandContext, invocation.request, compose.SealConfig{
		Executable:  config.EpackCoreExecutable,
		Destination: invocation.destination,
		Metadata:    invocation.metadata,
	})
	if err != nil {
		return finishSealFailure(stderr, err)
	}

	receipt := newSealReceipt(invocation, result, build)
	document, err := marshalContractJSON(receipt)
	if err != nil {
		return exitDelivery
	}
	if err := writeExact(stdout, document); err != nil {
		_ = writeExact(stderr, document)
		return exitDelivery
	}
	return exitOK
}

func decodeSealRequestContext(
	ctx context.Context,
	reader io.Reader,
	build version.Info,
) (sealInvocation, error) {
	if err := ctx.Err(); err != nil {
		return sealInvocation{}, err
	}
	decoded := make(chan decodeResult, 1)
	// Closing an os.File does not reliably interrupt an in-flight terminal or pipe read on every
	// supported host. This one worker belongs to the short-lived command process; the buffered result
	// lets it finish independently, and process exit ends a still-blocked read after cancellation.
	go func() {
		invocation, err := decodeSealRequest(reader, build)
		decoded <- decodeResult{invocation: invocation, err: err}
	}()

	select {
	case <-ctx.Done():
		return sealInvocation{}, ctx.Err()
	case result := <-decoded:
		if err := ctx.Err(); err != nil {
			return sealInvocation{}, err
		}
		return result.invocation, result.err
	}
}

func finishSealFailure(stderr io.Writer, err error) int {
	exitCode := sealExitCode(err)
	if writeErr := writeSealFailure(stderr, err); writeErr != nil {
		return exitInternal
	}
	return exitCode
}

func sealExitCode(err error) int {
	switch stableErrorCode(err) {
	case string(codeRequestTooLarge), string(codeRequestDepth), string(codeRequestDuplicate),
		string(codeRequestInvalidJSON), string(codeRequestShape), string(codeRequestVersion),
		string(codeRequestInvalid):
		return exitUsage
	case string(compose.CodeDeadline), string(compose.CodeSealDeadline), string(epackcli.CodeDeadline):
		return exitDeadline
	case string(compose.CodeCanceled), string(compose.CodeSealCanceled), string(epackcli.CodeCanceled):
		return exitCanceled
	default:
		return exitInternal
	}
}
