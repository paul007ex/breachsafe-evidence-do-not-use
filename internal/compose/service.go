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
	"strings"
	"unicode/utf8"

	"github.com/paul007ex/breachsafe-evidence/internal/epackcli"
)

// Admit copies the exact three caller artifacts once into the fixed private ePack layout while
// enforcing production bounds and expected SHA-256 values.
func Admit(ctx context.Context, request Request, layout epackcli.Layout) (Result, error) {
	return admit(ctx, request, layout, productionLimits())
}

// ValidateRequest checks the fixed artifact roles, path bounds, and expected digests without
// accessing the filesystem. Admit repeats these checks together with its private layout check.
func ValidateRequest(request Request) error {
	_, err := validateSources(request, productionLimits())
	return err
}

func admit(ctx context.Context, request Request, layout epackcli.Layout, bounds limits) (
	result Result,
	resultErr error,
) {
	if ctx == nil {
		return Result{}, newError(CodeInvalidRequest, "", errors.New("nil context"))
	}
	if err := ctx.Err(); err != nil {
		return Result{}, contextError("", err)
	}
	sources, err := validateRequest(request, layout, bounds)
	if err != nil {
		return Result{}, err
	}

	created := make([]string, 0, roleCount)
	defer func() {
		if resultErr == nil {
			return
		}
		if err := cleanup(created); err != nil {
			resultErr = newError(CodeCleanup, "", errors.Join(resultErr, err))
		}
	}()

	result.Artifacts = make([]Artifact, 0, roleCount)
	for _, role := range roleOrder {
		if err := ctx.Err(); err != nil {
			return Result{}, contextError(role, err)
		}
		destination, found := destinationFor(role, layout)
		if !found {
			return Result{}, newError(CodeInvalidRequest, role, errors.New("artifact role lost after validation"))
		}
		remaining := bounds.maxTotalBytes - result.TotalBytes
		artifact, destinationCreated, err := admitSource(
			ctx,
			sources[role],
			destination,
			min(bounds.maxArtifactBytes, remaining),
		)
		if destinationCreated {
			created = append(created, destination)
		}
		if err != nil {
			return Result{}, err
		}
		result.Artifacts = append(result.Artifacts, artifact)
		result.TotalBytes += artifact.Size
	}
	return result, nil
}

func validateRequest(request Request, layout epackcli.Layout, bounds limits) (map[Role]Source, error) {
	sources, err := validateSources(request, bounds)
	if err != nil {
		return nil, err
	}
	if err := validateLayout(layout); err != nil {
		return nil, newError(CodeInvalidRequest, "", err)
	}
	return sources, nil
}

func validateSources(request Request, bounds limits) (map[Role]Source, error) {
	if bounds.maxArtifactBytes < 1 || bounds.maxTotalBytes < bounds.maxArtifactBytes ||
		bounds.maxPathBytes < 1 {
		return nil, newError(CodeInvalidRequest, "", errors.New("admission limits are invalid"))
	}
	if len(request.Sources) != roleCount {
		return nil, newError(CodeInvalidRequest, "", errors.New("request must contain exactly three roles"))
	}
	sources := make(map[Role]Source, roleCount)
	for _, source := range request.Sources {
		if !validRole(source.Role) {
			return nil, newError(CodeInvalidRequest, "", errors.New("artifact role is unsupported"))
		}
		if _, duplicate := sources[source.Role]; duplicate {
			return nil, newError(CodeInvalidRequest, source.Role, errors.New("artifact role is duplicated"))
		}
		if !filepath.IsAbs(source.Path) || !utf8.ValidString(source.Path) ||
			strings.ContainsRune(source.Path, '\x00') || len(source.Path) > bounds.maxPathBytes {
			return nil, newError(CodeInvalidRequest, source.Role, errors.New("source path is invalid"))
		}
		if !validSHA256(source.SHA256) {
			return nil, newError(CodeInvalidRequest, source.Role, errors.New("expected SHA-256 is invalid"))
		}
		sources[source.Role] = source
	}
	for _, role := range roleOrder {
		if _, present := sources[role]; !present {
			return nil, newError(CodeInvalidRequest, role, errors.New("artifact role is missing"))
		}
	}
	return sources, nil
}

func validateLayout(layout epackcli.Layout) error {
	if !layout.IsFixed() {
		return errors.New("ePack input layout is not fixed")
	}
	workingDirectory := filepath.Dir(layout.CBOM)
	info, err := os.Lstat(workingDirectory)
	if err != nil {
		return errors.New("inspect private input directory")
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm()&0o077 != 0 {
		return errors.New("ePack input directory is not private")
	}
	return nil
}

func validRole(role Role) bool {
	switch role {
	case RoleCBOM, RoleOSCAL, RolePDF:
		return true
	default:
		return false
	}
}

func destinationFor(role Role, layout epackcli.Layout) (string, bool) {
	switch role {
	case RoleCBOM:
		return layout.CBOM, true
	case RoleOSCAL:
		return layout.OSCAL, true
	case RolePDF:
		return layout.Report, true
	default:
		return "", false
	}
}

func admitSource(
	ctx context.Context,
	source Source,
	destination string,
	maxBytes int64,
) (Artifact, bool, error) {
	if maxBytes < 1 {
		return Artifact{}, false, newError(CodeLimit, source.Role, errors.New("aggregate input limit exhausted"))
	}
	file, info, err := openSource(source.Path)
	if err != nil {
		return Artifact{}, false, newError(CodeSource, source.Role, err)
	}
	artifact, created, copyErr := copyOpened(ctx, file, info, source, destination, maxBytes)
	closeErr := file.Close()
	if copyErr != nil {
		return Artifact{}, created, copyErr
	}
	if closeErr != nil {
		return Artifact{}, created, newError(CodeSource, source.Role, errors.New("close admitted source"))
	}
	return artifact, created, nil
}

func copyOpened(
	ctx context.Context,
	source *os.File,
	info os.FileInfo,
	request Source,
	destination string,
	maxBytes int64,
) (Artifact, bool, error) {
	if info.Size() < 1 {
		return Artifact{}, false, newError(CodeSource, request.Role, errors.New("source is empty"))
	}
	if info.Size() > maxBytes {
		return Artifact{}, false, newError(CodeLimit, request.Role, errors.New("source exceeds admitted byte limit"))
	}

	// #nosec G304 -- destination is one of the fixed paths in the validated private ePack layout.
	output, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return Artifact{}, false, newError(CodeDestination, request.Role, errors.New("create private artifact copy"))
	}
	digest := sha256.New()
	reader := io.LimitReader(contextReader{ctx: ctx, reader: source}, maxBytes+1)
	copied, copyErr := io.CopyBuffer(io.MultiWriter(output, digest), reader, make([]byte, copyBufferSize))
	closeErr := output.Close()
	if contextErr := ctx.Err(); contextErr != nil {
		return Artifact{}, true, contextError(request.Role, contextErr)
	}
	if copyErr != nil {
		return Artifact{}, true, newError(CodeCopy, request.Role, errors.New("copy admitted source"))
	}
	if closeErr != nil {
		return Artifact{}, true, newError(CodeDestination, request.Role, errors.New("close private artifact copy"))
	}
	if copied > maxBytes {
		return Artifact{}, true, newError(CodeLimit, request.Role, errors.New("source grew beyond admitted byte limit"))
	}
	if copied < 1 {
		return Artifact{}, true, newError(CodeSource, request.Role, errors.New("source became empty during admission"))
	}
	actual := hex.EncodeToString(digest.Sum(nil))
	if actual != request.SHA256 {
		return Artifact{}, true, newError(CodeDigest, request.Role, errors.New("source digest did not match request"))
	}
	return Artifact{
		Role:   request.Role,
		Path:   destination,
		Size:   copied,
		SHA256: actual,
	}, true, nil
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r contextReader) Read(value []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(value)
}

func cleanup(paths []string) error {
	var cleanupErrors []error
	for index := len(paths) - 1; index >= 0; index-- {
		if err := os.Remove(paths[index]); err != nil && !os.IsNotExist(err) {
			cleanupErrors = append(cleanupErrors, errors.New("remove private artifact copy"))
		}
	}
	return errors.Join(cleanupErrors...)
}

func validSHA256(value string) bool {
	if len(value) != sha256.Size*2 || strings.ToLower(value) != value {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func contextError(role Role, err error) *Error {
	code := CodeCanceled
	if errors.Is(err, context.DeadlineExceeded) {
		code = CodeDeadline
	}
	return newError(code, role, err)
}
