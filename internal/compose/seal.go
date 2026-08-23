// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package compose

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/paul007ex/breachsafe-evidence/internal/epackcli"
	"github.com/paul007ex/breachsafe-evidence/internal/publish"
)

const attemptDirectoryPrefix = ".breachsafe-evidence."

type coreClient interface {
	Layout() epackcli.Layout
	BuildAndVerify(context.Context, epackcli.BuildMetadata) (epackcli.VerifiedPack, error)
}

type coreFactory func(context.Context, epackcli.Config) (coreClient, error)

type attemptLimits struct {
	maxPackBytes       int64
	maxDiagnosticBytes int64
	maxDuration        time.Duration
}

type attemptOperations struct {
	newCore   coreFactory
	publish   func(string, string) error
	removeAll func(string) error
	removeDir func(string) error
}

type packIdentity struct {
	size   int64
	sha256 string
}

// Seal admits exact artifacts, invokes the pinned official core to build and verify a standard
// Evidence Pack, and atomically publishes it. It owns one ephemeral private attempt directory, not
// a reusable workspace or durable job.
func Seal(ctx context.Context, request Request, config SealConfig) (SealResult, error) {
	return seal(ctx, request, config, productionAttemptLimits(), productionAttemptOperations())
}

func seal(
	ctx context.Context,
	request Request,
	config SealConfig,
	bounds attemptLimits,
	operations attemptOperations,
) (result SealResult, resultErr error) {
	if ctx == nil || bounds.maxPackBytes < 1 || bounds.maxDiagnosticBytes < 1 ||
		bounds.maxDuration < 1 || operations.newCore == nil || operations.publish == nil ||
		operations.removeAll == nil || operations.removeDir == nil {
		return SealResult{}, newError(CodeSealInvalid, "", errors.New("seal configuration is invalid"))
	}
	if err := ctx.Err(); err != nil {
		return SealResult{}, sealContextError(err)
	}
	if err := ValidateRequest(request); err != nil {
		return SealResult{}, err
	}
	if err := config.Metadata.Validate(); err != nil {
		return SealResult{}, err
	}
	if err := publish.ValidateDestination(config.Destination); err != nil {
		return SealResult{}, err
	}

	attemptContext, cancel := context.WithTimeout(ctx, bounds.maxDuration)
	defer cancel()

	destinationParent := filepath.Dir(config.Destination)
	if err := validateDestinationParent(destinationParent); err != nil {
		return SealResult{}, err
	}
	workspace, err := os.MkdirTemp(destinationParent, attemptDirectoryPrefix)
	if err != nil {
		return SealResult{}, newError(CodeWorkspace, "", errors.New("create private attempt directory"))
	}
	committed := false
	defer func() {
		if committed {
			return
		}
		if err := operations.removeAll(workspace); err != nil {
			cleanupErr := errors.New("remove private attempt directory")
			result = SealResult{}
			resultErr = newError(CodeSealCleanup, "", errors.Join(resultErr, cleanupErr))
		}
	}()

	// #nosec G302 -- the coordinator requires an exact owner-only attempt-directory mode.
	if err := os.Chmod(workspace, 0o700); err != nil {
		return SealResult{}, newError(CodeWorkspace, "", errors.New("secure private attempt directory"))
	}
	client, err := operations.newCore(attemptContext, epackcli.Config{
		Executable:       config.Executable,
		WorkingDirectory: workspace,
		MaxStdoutBytes:   bounds.maxDiagnosticBytes,
		MaxStderrBytes:   bounds.maxDiagnosticBytes,
	})
	if err != nil {
		return SealResult{}, sealStageError(attemptContext, err)
	}
	layout := client.Layout()
	admitted, err := Admit(attemptContext, request, layout)
	if err != nil {
		return SealResult{}, sealStageError(attemptContext, err)
	}
	verified, err := client.BuildAndVerify(attemptContext, config.Metadata)
	if err != nil {
		return SealResult{}, sealStageError(attemptContext, err)
	}
	if verified.Path != layout.StagingPack {
		return SealResult{}, newError(CodeOutput, "", errors.New("verified pack path violated fixed layout"))
	}
	identity, err := inspectPack(attemptContext, verified.Path, bounds.maxPackBytes)
	if err != nil {
		return SealResult{}, err
	}
	if err := prepareWorkspaceForPublish(workspace, verified.Path, operations.removeAll); err != nil {
		return SealResult{}, err
	}
	if err := attemptContext.Err(); err != nil {
		return SealResult{}, sealContextError(err)
	}
	if err := operations.publish(verified.Path, config.Destination); err != nil {
		return SealResult{}, err
	}

	committed = true
	workspaceRemoved := true
	if err := operations.removeDir(workspace); err != nil && !errors.Is(err, os.ErrNotExist) {
		// Publication is the commit point. Never return a retry-shaped error after a verified pack is
		// already visible; only an empty private directory can remain at this point.
		workspaceRemoved = false
	}
	return SealResult{
		Stream:           verified.Stream,
		PackDigest:       verified.PackDigest,
		FileSHA256:       identity.sha256,
		PackBytes:        identity.size,
		ArtifactCount:    verified.ArtifactCount,
		InputBytes:       admitted.TotalBytes,
		Core:             verified.Core,
		WorkspaceRemoved: workspaceRemoved,
	}, nil
}

func productionAttemptLimits() attemptLimits {
	return attemptLimits{
		maxPackBytes:       MaxPackBytes,
		maxDiagnosticBytes: MaxDiagnosticBytes,
		maxDuration:        MaxAttemptDuration,
	}
}

func productionAttemptOperations() attemptOperations {
	return attemptOperations{
		newCore: func(ctx context.Context, config epackcli.Config) (coreClient, error) {
			return epackcli.New(ctx, config)
		},
		publish:   publish.Publish,
		removeAll: os.RemoveAll,
		removeDir: os.Remove,
	}
}

func inspectPack(ctx context.Context, path string, maxBytes int64) (packIdentity, error) {
	file, info, err := openSource(path)
	if err != nil {
		return packIdentity{}, newError(CodeOutput, "", errors.New("open verified staging pack"))
	}
	if info.Mode() != 0o600 || info.Size() < 1 {
		_ = file.Close()
		return packIdentity{}, newError(CodeOutput, "", errors.New("verified staging pack is unsafe"))
	}
	if info.Size() > maxBytes {
		_ = file.Close()
		return packIdentity{}, newError(CodeOutputLimit, "", errors.New("verified staging pack exceeds limit"))
	}

	digest := sha256.New()
	reader := io.LimitReader(contextReader{ctx: ctx, reader: file}, maxBytes+1)
	copied, copyErr := io.CopyBuffer(digest, reader, make([]byte, copyBufferSize))
	closeErr := file.Close()
	if contextErr := ctx.Err(); contextErr != nil {
		return packIdentity{}, sealContextError(contextErr)
	}
	if copyErr != nil || closeErr != nil {
		return packIdentity{}, newError(CodeOutput, "", errors.New("hash verified staging pack"))
	}
	if copied > maxBytes {
		return packIdentity{}, newError(CodeOutputLimit, "", errors.New("verified staging pack grew beyond limit"))
	}
	if copied != info.Size() {
		return packIdentity{}, newError(CodeOutput, "", errors.New("verified staging pack changed while hashing"))
	}
	return packIdentity{size: copied, sha256: hex.EncodeToString(digest.Sum(nil))}, nil
}

func prepareWorkspaceForPublish(workspace, staging string, removeAll func(string) error) error {
	if filepath.Dir(staging) != workspace {
		return newError(CodeOutput, "", errors.New("staging pack escaped private attempt directory"))
	}
	entries, err := os.ReadDir(workspace)
	if err != nil {
		return newError(CodeSealCleanup, "", errors.New("inspect private attempt directory"))
	}
	stagingName := filepath.Base(staging)
	for _, entry := range entries {
		if entry.Name() == stagingName {
			continue
		}
		if err := removeAll(filepath.Join(workspace, entry.Name())); err != nil {
			return newError(CodeSealCleanup, "", errors.New("remove pre-publication attempt artifact"))
		}
	}
	entries, err = os.ReadDir(workspace)
	if err != nil || len(entries) != 1 || entries[0].Name() != stagingName {
		return newError(CodeSealCleanup, "", errors.New("private attempt directory did not quiesce"))
	}
	return nil
}

func validateDestinationParent(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return newError(CodeWorkspace, "", errors.New("inspect destination parent"))
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm()&0o022 != 0 {
		return newError(CodeWorkspace, "", errors.New("destination parent is unsafe"))
	}
	return nil
}

func sealContextError(err error) *Error {
	return newError(sealContextCode(err), "", err)
}

func sealStageError(ctx context.Context, err error) error {
	if contextErr := ctx.Err(); contextErr != nil {
		return newError(sealContextCode(contextErr), "", errors.Join(err, contextErr))
	}
	return err
}

func sealContextCode(err error) Code {
	if errors.Is(err, context.DeadlineExceeded) {
		return CodeSealDeadline
	}
	return CodeSealCanceled
}
