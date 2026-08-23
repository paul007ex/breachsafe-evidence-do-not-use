<!-- SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0 -->
# Security policy

## Contents

- [Supported versions](#supported-versions)
- [Report a vulnerability](#report-a-vulnerability)
- [Security boundary](#security-boundary)
- [Enforced checks](#enforced-checks)
- [Exceptions](#exceptions)

## Supported versions

| Version | Supported |
|---|---|
| `main` during development | Yes |
| Latest published release | Yes |
| Older releases | No backport commitment |

## Report a vulnerability

Do not file a public issue. Use
[GitHub Security Advisories](https://github.com/paul007ex/breachsafe-evidence/security/advisories/new)
and include impact, reproduction or proof of concept, tested commit/release, platform, and a safe
contact method.

Targets are acknowledgement within five business days, initial assessment within ten, and a fix or
coordinated-disclosure plan within thirty for critical/high findings.

## Security boundary

The compiler processes untrusted artifact names, metadata, files, archives, and report content. The
main risks are resource exhaustion; traversal or overwrite; source mutation; malformed pack or
renderer input; evidence loss or false favorable state; unsafe temporary output; dependency
substitution; and overclaiming integrity, authenticity, meaning, or compliance.

The product delegates pack-format and archive mechanics to a pinned official, components-disabled
`epack-core` executable and tests its actual behavior independently. It owns strict request decoding,
expected digest and claim-state checks, bounds, controlled process execution, cancellation, cleanup,
atomic no-clobber publication, redaction, stable errors, and honest report semantics.

The selected scratch image makes the root-owned coordinator/core sibling directory immutable only
under the supported launcher contract: numeric nonroot, read-only rootfs and inputs, one private
writable output, no network, no capabilities, `no-new-privileges`, bounded resources, and no
container socket or executable-path override. Container-daemon authority remains inside the trusted
host boundary.

## Enforced checks

- `go fmt`, `go vet`, selected lint, unit tests, race tests, and focused fuzz targets;
- `go mod verify`, unexpected replace/workspace/vendor audit, `govulncheck`, and dependency license
  inventory;
- official core platform checksum, version/commit, component-disabled state, available provenance,
  and exact top-level attribution checks;
- fail-closed scratch-context assembly, reproducible OCI bytes, exact four-layer tree/configuration,
  hardened real-artifact execution, and an ephemeral image SBOM without upload or push;
- separate official-core binary vulnerability qualification and complete compiled-dependency
  attribution gates before any image or bundle distribution;
- no-shell process tests for fixed argv, environment, working directory, cancellation, bounded
  diagnostics, child cleanup, and runtime-download rejection;
- pinned-vector discovery with pass/fail/skip/non-executing counts;
- real-artifact byte-for-byte build, verify, extract, and official-core observation;
- traversal, collisions, reserved paths, links/special entries, limits, mutation, tamper, cleanup,
  and atomic-publication adversarial tests;
- PDF text extraction and rendered-page inspection with bounded/adversarial fixtures;
- secret scan, `reuse lint`, supported-target CGO-disabled builds, SBOM, checksums, and provenance.

No skipped, missing, undiscovered, or log-only case is security evidence. No public conformance claim
is allowed while the compatibility record lists unresolved blockers.

## Exceptions

Security exceptions require a reviewed decision record and a concrete expiry date or blocking issue:

```text
SECURITY EXCEPTION ACCEPTED: <rule>, because <reason>, expires <date or issue>
```

Silent or permanent exceptions do not exist.
