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

Build a small Go evidence compiler with a thin CLI. It accepts already-produced CycloneDX CBOM,
OSCAL, and PDF artifacts, enforces a bounded composition contract, and seals the exact bytes into a
standard Evidence Pack through a pinned official, components-disabled
[`locktivity/epack`](https://github.com/locktivity/epack) core executable. M1 adds the human PDF
projection through a separate Go renderer decision.

This repository owns BreachSAFE artifact admission, expected digest and correlation-claim policy,
bounded child execution, report semantics, PDF rendering, atomic publication, and its versioned
JSON-and-files CLI contract. Upstream ePack owns the envelope, manifest, path rules, hashing, archive
operations, provenance, signing primitives, and verification.

- Archetype: internal-first Go module plus thin CLI
- Module: `github.com/paul007ex/breachsafe-evidence`
- Go language baseline: `1.26.0`, matching ePack; pinned security toolchain: `1.26.6`
- Architecture decision: [ADR 0002](docs/decisions/0002-use-pinned-epack-core-process-boundary.md)
- Architecture tracker: [issue #17](https://github.com/paul007ex/breachsafe-evidence/issues/17)
- Foundation migration: [issue #18](https://github.com/paul007ex/breachsafe-evidence/issues/18)

The inherited scaffold is retired and preserved only under `archive/legacy-cli-scaffold/`. It is
not an alternate implementation and must not be extended. Issue #18 establishes the active Go
foundation, and issue #6 pins every supported upstream byte and provenance identity. Issue #8 owns
the first pack behavior.

## Standing invariants

- **License.** This is a source-available BreachSAFE Enterprise component. All first-party files
  use `PolyForm-Noncommercial-1.0.0`. Preserve every third-party license, copyright, and notice;
  never describe this repository as open source or commercially reusable under PolyForm.
- **Go only.** Ship one Go module and CGO-disabled release binaries. Do not add another application
  runtime, FFI bridge, sidecar, wheel, or dual implementation.
- **Pinned official core only in M0.** Invoke the exact approved, components-disabled `epack-core`
  executable by absolute path with no shell, controlled argv/environment/working directory, bounded
  output, caller cancellation, and verified release identity. Do not import ePack Go packages,
  download binaries at runtime, copy implementation source, or enable components. Direct public Go
  packages are an ADR-governed fallback only.
- **Scratch is the selected runtime, not release permission.** Assemble only the copy-only scratch
  image defined by ADR 0002 from already-qualified bytes. Keep both sibling executables root-owned,
  run numeric nonroot, expose only the private output seed, and add no base distribution, shell,
  package manager, or runtime fetch. Never upload, push, or otherwise distribute an image or bundle
  until issue #31 clears the official-core vulnerability gate and issue #32 proves complete compiled
  dependency attribution.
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

Use an **artifact compiler pipeline**: one transaction-script attempt coordinator, a functional
admission core, an imperative shell, and one narrow anti-corruption seam around the pre-1.0 official
core process contract.

```text
exact CycloneDX CBOM
        |-> bounded CBOM projection -> ReportModel -> Go PDF renderer -> exact PDF
        `-> external Mint-OSCAL -> exact POA&M

bounded schema-v1 transport -> exact CBOM + optional digest-linked POA&M + same PDF
        -> strict decode/map -> preflight -> private same-filesystem attempt -> admit exact bytes
        -> pinned epack-core build -> verify -> bound/hash -> clean -> atomic publish
        -> path-free receipt outside the standard pack
```

Keep the command entry point tiny. Package by capability, not generic controller/service/repository
layers. Keep every BreachSAFE package under `internal/` until a named external Go caller requires a
reviewed public contract. Keep renderer types out of the report model. Keep ePack argv, version,
diagnostic, and exit behavior inside the minimum process seam needed to contain pre-1.0 drift. Do
not create a general command runner or mirror the upstream CLI.

Target shape, added only as accepted issues require it:

```text
cmd/breachsafe-evidence/main.go       one error/exit boundary
internal/cli/                         strict transport DTOs, receipts, streams, and thin commands
internal/compose/                     artifact admission, linkage, limits, and composition
internal/report/                      renderer-neutral report facts and validation
internal/pdf/                         selected Go renderer adapter
internal/epackcli/                    pinned fixed process compatibility seam
internal/publish/                     same-filesystem staging and no-clobber publication
internal/version/                     build and dependency identity
testdata/                             license-safe artifacts, vectors, and golden output
```

## Go conventions

- Follow `breachsafe-go-engineering` plus `breachsafe-epack-go` from `breachsafe-common`.
- Put `context.Context` first on cancellable build, report, sign, and verify operations.
- Use explicit constructors/options, instance-owned command state, deterministic ordering, and
  numerically bounded inputs/outputs. Issue #3 must admit each limit before implementation. Avoid
  globals, service locators, speculative interfaces, and `any` escape hatches.
- Preserve error identity with `%w`; classify child start, cancellation, exit, output-contract,
  verification, and publication failures in a small stable BreachSAFE namespace. Never branch on
  human error text.
- Bound encoded JSON before parsing; enforce depth, duplicate-key, and exact case-sensitive field
  gates before typed decoding. Do not put JSON tags on composition types or echo filesystem paths in
  receipts.
- Keep stdout deterministic and machine-readable; send bounded, redacted diagnostics to stderr.
- Resolve the official core only as the exact sibling of the real running coordinator executable.
  No request, flag, environment value, relative path, or `PATH` search selects executable code.
- Encode each response completely before an exact write. If stdout fails after publication, replay
  the same truthful published receipt to stderr and exit 74; never return a retry-shaped failure for
  an already committed pack.
- Keep the exact CBOM bytes separate from the report projection. If issue #4 admits the official
  CycloneDX Go module, isolate only the minimal version-sensitive projection needed by the report;
  do not wrap or mirror its full model.
- Render the PDF once and reuse that exact byte sequence for standalone download and pack input.
- Invoke an absolute approved executable without a shell. Pass fixed flags and fixed standard
  artifact destinations, control inherited environment and working directory, bound stdout/stderr,
  wait for cancellation cleanup, and never perform a runtime binary download.
- Write to a same-filesystem temporary target, run pinned `epack verify --integrity-only`, then
  atomically publish without clobbering an existing output.
- Record the official semantic `pack_digest` separately from the exact outer `.epack` file SHA-256.
  Repeated official builds are not assumed to produce byte-identical archives.
- Record the Go version, module/source commit, ePack version/commit/platform SHA-256, Evidence Pack
  spec commit, renderer version, binary version, and build commit in release evidence.

## Required gates

Issue #18 makes these commands real before product implementation. Do not document a PASS until the
command actually executes against the selected bytes.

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

Also require process-seam and runtime-download guards, real-artifact exact-byte round trips, official
core extraction, pinned-vector discovery counts, CGO-disabled supported-target coordinator builds,
official binary checksum/provenance/license checks, secret scan, SBOM/checksums, and provenance
evidence. The dispatch-only image rehearsal must prove reproducible OCI bytes, the exact scratch
tree/configuration, and the hardened launcher shape without uploading or pushing. Binary-mode
official-core vulnerability qualification and complete compiled-dependency attribution remain
separate blocking gates; an image-structure PASS cannot replace them. Report each gate as PASS,
FAIL, or NOT RUN.

## Working process

1. Use one predictable pressure-test root: `/tmp/go-pressuretest/`. Put probes, logs, rendered pages,
   issue/PR bodies, and isolated worktrees beneath it.
2. Before changing a dependency or public contract, record the target SHA, Go/module/workspace state,
   exact upstream pins, and accepted issue.
3. Any non-surgical change requires an ADR with a scored options table, steelman and kill shot for
   each serious alternative, pressure evidence, and explicit consequences before code.
4. Keep the official `epack-core` binary as the sole M0 pack runtime and interoperability verifier.
   A second pack implementation requires the ADR 0002 flip condition and a new accepted decision.
5. PDF-library acceptance requires real report fixtures, extracted-text checks, rendered-page image
   inspection, long-table pagination, Unicode/font coverage, metadata checks, and explicit
   accessibility/PDF-A limits.

## Skills

Canonical skills live in `paul007ex/breachsafe-common/skills`; update them there and sync them into
consumer repos. The Evidence manifest and `breachsafe-epack-go` skill are available on
`breachsafe-common` `main` through issue #16 / PR #17. Common
[#18](https://github.com/paul007ex/breachsafe-common/issues/18) tracks the manifest's remaining
Go/CBOM/Mint/docs truth-up. Do not hand-edit installed copies.
