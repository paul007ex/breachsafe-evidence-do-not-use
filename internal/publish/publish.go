// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package publish atomically moves one private staging pack to a final path without replacing any
// existing filesystem entry. Verification remains the caller's separate prerequisite.
package publish

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// MaxPathBytes bounds both staging and destination paths before filesystem access.
const MaxPathBytes = 4096

// ValidateDestination checks only the destination path syntax required by Publish. It never
// accesses the filesystem or checks whether the destination exists.
func ValidateDestination(destination string) error {
	if !validPath(destination) {
		return newError(CodeInvalidPath, errors.New("publication destination is invalid"))
	}
	return nil
}

// Publish moves a non-empty 0600 regular pack out of its private staging directory using the
// supported platform's atomic no-replace operation. A failed call leaves staging intact and never
// removes or replaces a destination.
func Publish(staging, destination string) error {
	if !validPath(staging) || staging == destination {
		return newError(CodeInvalidPath, errors.New("publication paths are invalid"))
	}
	if err := ValidateDestination(destination); err != nil {
		return err
	}
	if err := validateStaging(staging); err != nil {
		return err
	}
	if err := renameNoReplace(staging, destination); err != nil {
		return classifyRename(err)
	}
	return nil
}

func validPath(path string) bool {
	root := filepath.VolumeName(path) + string(filepath.Separator)
	return filepath.IsAbs(path) && utf8.ValidString(path) &&
		!strings.ContainsRune(path, '\x00') && len(path) <= MaxPathBytes &&
		filepath.Clean(path) == path && path != root
}

func validateStaging(path string) error {
	parent, err := os.Lstat(filepath.Dir(path))
	if err != nil {
		return newError(CodeSource, filesystemCause(err))
	}
	if !parent.IsDir() || parent.Mode()&os.ModeSymlink != 0 || parent.Mode().Perm()&0o077 != 0 {
		return newError(CodeSource, errors.New("staging directory is not private"))
	}
	info, err := os.Lstat(path)
	if err != nil {
		return newError(CodeSource, filesystemCause(err))
	}
	if !info.Mode().IsRegular() || info.Size() < 1 || info.Mode() != 0o600 {
		return newError(CodeSource, errors.New("staging pack is unsafe"))
	}
	return nil
}

func classifyRename(err error) error {
	code := CodeFailed
	switch {
	case errors.Is(err, errDestinationExists), errors.Is(err, errDestinationNotEmpty):
		code = CodeCollision
	case errors.Is(err, errCrossDevice):
		code = CodeCrossDevice
	case errors.Is(err, errUnsupported):
		code = CodeUnsupported
	}
	return newError(code, err)
}

func filesystemCause(err error) error {
	var pathError *fs.PathError
	if errors.As(err, &pathError) {
		return pathError.Err
	}
	return err
}
