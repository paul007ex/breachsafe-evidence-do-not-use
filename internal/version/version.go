// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package version reports the coordinator and expected upstream build identity.
package version

import (
	"encoding/json"
	"fmt"
	"io"
	"runtime"
)

const (
	schemaVersion = 1
	programName   = "breachsafe-evidence"

	// These compiled values must match build/epack-core.lock.json; drift tests enforce the link.
	expectedEpackVersion    = "0.3.0"
	expectedEpackCommit     = "878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8"
	expectedEpackSpecCommit = "9b44a84b5fbf23103e0240e148f5678667aa2613"
)

var (
	buildVersion = "dev"
	buildCommit  = "unknown"
)

// Info is the version command's schema version 1 response.
type Info struct {
	SchemaVersion int       `json:"schema_version"`
	Name          string    `json:"name"`
	Version       string    `json:"version"`
	Commit        string    `json:"commit"`
	GoVersion     string    `json:"go_version"`
	EpackCore     EpackCore `json:"epack_core"`
}

// EpackCore identifies the official core expected by this coordinator build.
type EpackCore struct {
	Version           string `json:"version"`
	Commit            string `json:"commit"`
	SpecCommit        string `json:"spec_commit"`
	ComponentsEnabled bool   `json:"components_enabled"`
}

// Current returns an immutable snapshot of the current build identity.
func Current() Info {
	return Info{
		SchemaVersion: schemaVersion,
		Name:          programName,
		Version:       buildVersion,
		Commit:        buildCommit,
		GoVersion:     runtime.Version(),
		EpackCore: EpackCore{
			Version:           expectedEpackVersion,
			Commit:            expectedEpackCommit,
			SpecCommit:        expectedEpackSpecCommit,
			ComponentsEnabled: false,
		},
	}
}

// WriteJSON writes one compact JSON object followed by a newline.
func WriteJSON(w io.Writer) error {
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(Current()); err != nil {
		return fmt.Errorf("encode version info: %w", err)
	}
	return nil
}
