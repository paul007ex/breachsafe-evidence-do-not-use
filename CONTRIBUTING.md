<!-- SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0 -->
# Contributing to BreachSAFE Evidence

Read [README.md](README.md), [CLAUDE.md](CLAUDE.md), and
[ADR 0002](docs/decisions/0002-use-pinned-epack-core-process-boundary.md) before changing the
repository. ADR 0001 is retained as superseded history.

## Contents

- [Current gate](#current-gate)
- [Workflow](#workflow)
- [Change governance](#change-governance)
- [Go baseline and style](#go-baseline-and-style)
- [Required gates](#required-gates)
- [Dependencies](#dependencies)
- [Security and license](#security-and-license)

## Current gate

The Go architecture, issue
[#18](https://github.com/paul007ex/breachsafe-evidence/issues/18) foundation, issue #6 upstream
pins, issue #8 process seam, and the focused issue #3 artifact-admission slice are implemented
internally. Issue #3's atomic publication and internal attempt coordinator are also implemented.
The exact schema-v1 request/receipt adapter is implemented under `internal/cli`, but the coordinator
is not yet exposed through a user sealer command. Issues #3 and #8 own that later wiring and
remaining hardening; issues #4 and #5 separately gate report and PDF behavior. Material under
`archive/legacy-cli-scaffold/` is historical reference only; never import, execute, package, test,
release, or extend it.

## Workflow

1. Open or select a GitHub issue before non-trivial work.
2. Branch from `main` using `<type>/<issue>-<description>`.
3. Keep one concern per PR and link the issue.
4. Pressure-test dependencies and major designs beneath `/tmp/go-pressuretest/`.
5. Run every applicable gate and report PASS, FAIL, or NOT RUN with a reason.
6. Use Conventional Commits and a DCO sign-off.
7. Open a PR; never commit directly to `main`.

## Change governance

A change is non-surgical when it exceeds roughly 150 lines or eight files, carries a `major` label,
or touches a core path. Record the decision before code under `docs/decisions/`, using the template.
The ADR must include a scored options table, a steelman and kill shot for serious alternatives,
pressure-test evidence, consequences, and falsifiable acceptance gates.

## Go baseline and style

- Go language baseline `1.26.0`, matching ePack, with the exact security-patched toolchain recorded
  by the `toolchain` directive.
- Apply `breachsafe-go-engineering` and `breachsafe-epack-go` from `breachsafe-common`.
- Keep `main.go` tiny and package by capability.
- Pass `context.Context` through blocking operations; preserve error identity with `%w`.
- Bound all untrusted inputs and outputs; keep diagnostics structured and redacted.
- Document exported symbols; avoid global mutable state, speculative interfaces, framework layers,
  and caller-controlled subprocess state.
- Every first-party file carries `SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0`.

## Required gates

Run at least:

```bash
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go mod verify
govulncheck ./...
reuse lint
git diff --check
```

Untrusted parsers require focused fuzz targets. ePack integration requires process-boundary tests,
real-artifact exact-byte round trips, asserted vector discovery, and independent extraction with the
pinned official core binary. PDF work also requires extracted-text and rendered-page image
inspection.

## Dependencies

Every runtime dependency or executable needs an issue-backed justification, exact version and source
pin, maintainer/activity review, redistribution-compatible license, vulnerability and transitive
graph review, supported platform/toolchain proof, and evidence that it replaces meaningful local
code. Official ePack binaries also require platform SHA-256, release provenance, version/capability
checks, and Apache license/notice material. A PDF library must pass issue #5; appearing in a spike
does not admit it.

## Security and license

Report vulnerabilities privately through [GitHub Security Advisories](SECURITY.md). By
contributing, you confirm authority to license your contribution under
`PolyForm-Noncommercial-1.0.0`, provide accurate provenance for third-party material, and agree to
the [Code of Conduct](CODE_OF_CONDUCT.md).
