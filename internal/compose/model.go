// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package compose owns exact artifact-role admission into the private ePack input layout.
package compose

const (
	// MaxArtifactBytes matches the pinned ePack v0.3.0 and Draft per-artifact default.
	MaxArtifactBytes int64 = 100 << 20
	// MaxTotalBytes is the aggregate of the three fixed per-role ceilings.
	MaxTotalBytes int64 = 3 * MaxArtifactBytes
	// MaxSourcePathBytes bounds each deployment path before any filesystem access.
	MaxSourcePathBytes = 4096

	roleCount      = 3
	copyBufferSize = 64 << 10
)

// Role identifies one fixed M0 artifact role. It is product policy, not an ePack path or manifest
// field.
type Role string

const (
	RoleCBOM  Role = "cbom"
	RoleOSCAL Role = "oscal"
	RolePDF   Role = "pdf"
)

var roleOrder = [...]Role{RoleCBOM, RoleOSCAL, RolePDF}

// Source is one caller artifact plus the exact SHA-256 the authorized host expects.
type Source struct {
	Role   Role
	Path   string
	SHA256 string
}

// Request contains exactly one source for every fixed M0 role.
type Request struct {
	Sources []Source
}

// Artifact records the coordinator-owned copy admitted for one role.
type Artifact struct {
	Role   Role
	Path   string
	Size   int64
	SHA256 string
}

// Result records admitted copies in deterministic role order.
type Result struct {
	Artifacts  []Artifact
	TotalBytes int64
}

type limits struct {
	maxArtifactBytes int64
	maxTotalBytes    int64
	maxPathBytes     int
}

func productionLimits() limits {
	return limits{
		maxArtifactBytes: MaxArtifactBytes,
		maxTotalBytes:    MaxTotalBytes,
		maxPathBytes:     MaxSourcePathBytes,
	}
}
