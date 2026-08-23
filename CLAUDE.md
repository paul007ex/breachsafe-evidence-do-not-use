<!-- SPDX-FileCopyrightText: BreachSAFE -->
<!-- SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0 -->
# CLAUDE.md: BreachSAFE Evidence

## Contents

- [Repository mission](#repository-mission)
- [Standing invariants](#standing-invariants)
- [Design pattern](#design-pattern)
- [Go conventions](#go-conventions)
- [Required gates](#required-gates)
- [Working process](#working-process)
- [Skills](#skills)

## Repository mission

Build a small Go evidence compiler with a thin CLI. It accepts an already-produced CycloneDX CBOM,
projects source-declared observations into one human PDF, optionally admits digest-linked governed
facts from an already-produced Mint-OSCAL POA&M, and composes the exact artifacts into a standard
Evidence Pack through pinned public
[`locktivity/epack`](https://github.com/locktivity/epack) Go packages.

This repository owns BreachSAFE artifact admission, explicit cross-artifact linkage, report
semantics, PDF rendering, and its versioned JSON-and-files CLI contract. Upstream epack owns the
envelope, manifest, path rules, hashing, archive operations, provenance, signing primitives, and
verification.

- Archetype: internal-first Go module plus thin CLI
- Module: `github.com/paul007ex/breachsafe-evidence`
- Go baseline: `1.26.0`, matching the pinned epack baseline
- Architecture decision: [ADR 0001](docs/decisions/0001-portable-evidence-pack-envelope.md)
- Architecture tracker: [issue #17](https://github.com/paul007ex/breachsafe-evidence/issues/17)
- Foundation migration: [issue #18](https://github.com/paul007ex/breachsafe-evidence/issues/18)

The inherited scaffold is retired and preserved only under `archive/legacy-cli-scaffold/`. It is
not an alternate implementation and must not be extended. Issue #18 establishes the active Go
foundation before product code begins. Until that issue lands, only architecture, requirements,
compatibility, skill, and foundation-plan changes are allowed.

## Standing invariants

- **License.** This is a source-available BreachSAFE Enterprise component. All first-party files
  use `PolyForm-Noncommercial-1.0.0`. Preserve every third-party license, copyright, and notice;
  never describe this repository as open source or commercially reusable under PolyForm.
- **Go only.** Ship one Go module and CGO-disabled release binaries. Do not add another application
  runtime, FFI bridge, sidecar, wheel, or dual implementation.
- **Public epack API only.** Pin exact module bytes and import only supported public packages such as
  `pack`, `pack/builder`, `pack/merge`, `pack/verify`, `sign`, and public typed errors. Never import,
  copy, vendor, or fork `github.com/locktivity/epack/internal/...`.
- **No parallel envelope.** Do not add BagIt, a custom manifest, ZIP writer, path policy, hash,
  extractor, merger, signer, verifier, workspace, registry, remote, or fallback format.
- **Artifact-in.** Collection, tool execution, orchestration, authorization, interpretation, OSCAL
  generation, tenancy, storage, retention, and signing trust policy remain outside this repository.
- **One semantic owner.** The report may project source-declared CBOM observations and producer
  assertions with explicit labels, but it never duplicates Mint-OSCAL's classification registry,
  derived readiness rules, producer cross-check, risk statements, or control map. Mint-derived
  conclusions require an exact digest-linked Mint POA&M.
- **No custom CBOM implementation.** Qualify a maintained Go library against the real QuReddy 1.7
  artifact. Do not add a BreachSAFE CycloneDX schema or general wire parser.
- **TAO stays independent.** No TAO runtime, adapter, schema, mission, grant, lock, or receipt enters
  the component or its milestones.
- **Claims stay honest.** Integrity is not authenticity; neither proves authorization,
  completeness, same-run correlation, governed meaning, control satisfaction, or compliance.
  Missing, failed, partial, unavailable, conflicting, and `UNKNOWN` evidence never becomes
  favorable output.
- **Issue-driven, branch and PR only.** Open an issue before non-trivial work, branch from `main`,
  keep one concern per PR, and never commit directly to `main`.
- **Quality gates are not theater.** Do not skip tests, weaken a gate, hide vector discovery failure,
  or turn a known upstream failure into an expected pass.

## Design pattern

Use an **artifact compiler pipeline**: functional core, imperative shell, and one narrow
anti-corruption seam around the pre-1.0 epack dependency.

```text
exact CycloneDX CBOM
        |-> bounded CBOM projection -> ReportModel -> Go PDF renderer -> exact PDF
        `-> external Mint-OSCAL -> exact POA&M

exact CBOM + optional digest-linked POA&M + same PDF
        -> validate bounds + explicit linkage
        -> epack public APIs -> reopen + verify -> atomic no-clobber publish
```

Keep the command entry point tiny. Package by capability, not generic controller/service/repository
layers. Keep every BreachSAFE package under `internal/` until a named external Go caller requires a
reviewed public contract. Keep renderer types out of the report model and epack types behind the
minimum compatibility seam needed to contain pre-1.0 API drift. Do not wrap public epack calls with
renamed pass-through methods.

Target shape, added only as accepted issues require it:

```text
cmd/breachsafe-evidence/main.go       one error/exit boundary
internal/cli/                         thin commands and versioned machine contract
internal/build/                       artifact admission, linkage, limits, and composition
internal/report/                      renderer-neutral report facts and validation
internal/pdf/                         selected Go renderer adapter
internal/epackapi/                    pinned API compatibility seam
internal/version/                     build and dependency identity
testdata/                             license-safe artifacts, vectors, and golden output
```

## Go conventions

- Follow `breachsafe-go-engineering` plus `breachsafe-epack-go` from `breachsafe-common`.
- Put `context.Context` first on cancellable build, report, sign, and verify operations.
- Use explicit constructors/options, instance-owned command state, deterministic ordering, and
  numerically bounded inputs/outputs. Issue #3 must admit each limit before implementation. Avoid
  globals, service locators, speculative interfaces, and `any` escape hatches.
- Preserve error identity with `%w`; classify epack failures through public typed codes and
  translate once at the CLI boundary. Never branch on message text.
- Keep stdout deterministic and machine-readable; send bounded, redacted diagnostics to stderr.
- Keep the exact CBOM bytes separate from the report projection. If issue #4 admits the official
  CycloneDX Go module, isolate only the minimal version-sensitive projection needed by the report;
  do not wrap or mirror its full model.
- Render the PDF once and reuse that exact byte sequence for standalone download and pack input.
- Write to a same-filesystem temporary target, reopen and verify, then atomically publish without
  clobbering an existing output.
- Record the Go version, module sums, source commit, epack version/commit, Evidence Pack spec commit,
  renderer version, binary version, and build commit in release evidence.

## Required gates

Issue #18 must make these commands real before product implementation. Do not document a PASS until
the command actually executes against the selected bytes.

```text
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go test ./... -run=Fuzz -fuzztime=10s
go mod verify
govulncheck ./...
reuse lint
git diff --check
```

Also require an import guard, real-artifact exact-byte round trips, independent `epack-core`
verification, pinned-vector discovery counts, CGO-disabled supported-target builds, secret scan,
SBOM/checksums, and provenance evidence. Report each gate as PASS, FAIL, or NOT RUN.

## Working process

1. Use one predictable pressure-test root: `/tmp/go-pressuretest/`. Put probes, logs, rendered pages,
   issue/PR bodies, and isolated worktrees beneath it.
2. Before changing a dependency or public contract, record the target SHA, Go/module/workspace state,
   exact upstream pins, and accepted issue.
3. Any non-surgical change requires an ADR with a scored options table, steelman and kill shot for
   each serious alternative, pressure evidence, and explicit consequences before code.
4. Keep the official `epack-core` binary as an independent acceptance oracle, not a product runtime
   dependency.
5. PDF-library acceptance requires real report fixtures, extracted-text checks, rendered-page image
   inspection, long-table pagination, Unicode/font coverage, metadata checks, and explicit
   accessibility/PDF-A limits.

## Skills

Canonical skills live in `paul007ex/breachsafe-common/skills`; update them there and sync them into
consumer repos. The Evidence manifest and `breachsafe-epack-go` skill are available on
`breachsafe-common` `main` through issue #16 / PR #17. Common
[#18](https://github.com/paul007ex/breachsafe-common/issues/18) tracks the manifest's remaining
Go/CBOM/Mint/docs truth-up. Do not hand-edit installed copies.
