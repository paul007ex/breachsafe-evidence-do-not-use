<!-- SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0 -->
# 0001: Adopt a Go-native evidence compiler over public epack APIs

- **Date:** 2026-08-22
- **Status:** Superseded by [ADR 0002](0002-use-pinned-epack-core-process-boundary.md)
- **Deciders:** BreachSAFE maintainers
- **Decision issue:** [#17](https://github.com/paul007ex/breachsafe-evidence/issues/17)
- **Foundation issue:** [#18](https://github.com/paul007ex/breachsafe-evidence/issues/18)
- **Related:** #1, #2, #3, #4, #5, #6, #8, #10, #11, #16, #19
- **Revision:** Supersedes the unmerged BagIt design and the later external-CLI runtime proposal;
  preserves their artifact-in boundary and rejection of local pack mechanics
- **Successor:** [ADR 0002: Use a pinned epack-core process boundary](0002-use-pinned-epack-core-process-boundary.md)
- **Navigation:** [Documentation index](../README.md)

## Contents

- [Decision](#decision)
- [Ownership](#ownership)
- [Design pattern](#design-pattern)
- [Options](#options)
- [Pressure-test evidence](#pressure-test-evidence)
- [Security and correctness rules](#security-and-correctness-rules)
- [Milestones](#milestones)
- [Consequences](#consequences)

## Decision

This section records the decision accepted on 2026-08-22. Later executable pressure tests changed
the selected integration seam. ADR 0002 is current.

Implement `breachsafe-evidence` as one Go 1.26.0 module with a thin CLI. Keep BreachSAFE packages
internal until a named external Go caller justifies a reviewed public contract. Import the exact
pinned public APIs from `github.com/locktivity/epack` for Evidence Pack build, open, read, verify,
extract, merge, and sign operations. Signing is admitted only by a separate accepted requirement.

The selected boundary is:

```text
exact CBOM + optional digest-linked Mint POA&M
                    |
                    v
          breachsafe-evidence (Go)
            1. validate bounds and explicit linkage
            2. render a human PDF exactly once when requested
            3. call pinned public epack APIs
            4. reopen and verify the result
            5. atomically publish without clobbering
                    |
          |                            |
          v                            v
   standalone PDF                 standard .epack
  authorized host               Enterprise consumer
```

The official components-disabled `epack-core` binary remains an independent test oracle and
interoperability target. It is not a product runtime dependency. The Evidence Pack specification
and vectors remain normative; epack is the selected, replaceable implementation.

An authorized product workflow first obtains one exact CycloneDX CBOM from QuReddy or another
admitted producer. It sends those same CBOM bytes to Mint-OSCAL for an OSCAL POA&M and to this
compiler for the human PDF. It then gives this compiler the exact CBOM, Mint POA&M, and PDF for
standard pack composition. This component does not discover, install, import, or spawn those
external producers. It directly calls only an admitted Go CBOM library, the selected Go PDF
library, and public epack APIs.

The PDF's inventory and producer assertions are based on source-declared CBOM facts and labeled as
such. The compiler does not port or duplicate Mint's algorithm classification, derived readiness
policy, risk statements, or NIST control mapping. If the PDF includes Mint-derived conclusions or
its producer cross-check, it reads them from the exact digest-linked Mint POA&M and preserves their
derived/confirmed/conflicting authority. Qurum/ETC enrichment is optional future input under a
separate accepted contract; it is not a dependency or milestone edge in the first closed loop.

The PDF renderer is a separate dependency decision. It must be written in Go, consume a
renderer-neutral report model, pass the real visual/text/security matrix, and leak no renderer types
into the machine contract. No generated standalone HTML is in the initial scope; the browser UI is
the live HTML surface.

## Ownership

| Capability | Owner |
|---|---|
| Evidence Pack format and normative behavior | Pinned `locktivity/evidence-pack` specification and vectors |
| Pack layout, manifest, paths, digests, archive safety, provenance, signing primitives, verification | Pinned public `locktivity/epack` Go packages |
| Artifact admission, bounds, explicit run/subject/source linkage | `breachsafe-evidence` |
| CBOM-to-observed-report projection and human PDF | `breachsafe-evidence` |
| CycloneDX wire model and schema support | Admitted maintained Go library; official CycloneDX Go module is the current candidate |
| CBOM and producer-native JSON | QuReddy or another admitted producer |
| Readiness, risk, and control mapping | Mint-OSCAL |
| OSCAL POA&M generation and semantic checks | Mint-OSCAL |
| Authoritative OSCAL schema validation | An admitted NIST validator in the product workflow |
| Optional governed enrichment | Qurum/ETC or another interpreter under a separate accepted contract |
| Collection and orchestration | External producer workflow; TAO only where independently selected |
| Tenancy, jobs, authorization, storage, retention, entitlement, signing trust policy | Enterprise host |
| CBOM, JSON, and PDF delivery | Authorized BreachSAFE product host |

TAO has no dependency, import, runtime, adapter, schema, API, artifact, or milestone edge into this
repository. Full epack components, collectors, tools, dispatch, catalog, registry, and remote
machinery are also outside.

## Design pattern

Use an **artifact compiler pipeline** implemented as a functional core with an imperative shell and
a narrow anti-corruption seam around the pre-1.0 epack dependency.

- Internal build and report packages own BreachSAFE semantics. A versioned
  JSON-and-files contract is the initial caller boundary.
- `internal/epackapi` contains only the compatibility surface required to isolate pinned API drift;
  it does not mirror epack's domain or rename pass-through calls.
- `internal/pdf` adapts the independently selected renderer to `internal/report`.
- `internal/cli` owns deterministic JSON/error presentation; `main.go` owns one exit boundary.
- Interfaces appear only for a real caller or second implementation, not as speculative layers.
- Exact CBOM, JSON, OSCAL, and rendered PDF bytes are never reconstructed for packaging.
- CBOM parsing delegates to an admitted maintained Go library. BreachSAFE owns only the bounded
  projection from supported CBOM fields into `ReportModel`, not another CycloneDX implementation.
- Report code renders source observations, source-labeled producer assertions, and linked Mint
  conclusions; it does not contain a second readiness registry, risk policy, or control crosswalk.

Target shape:

```text
breachsafe-evidence/
├── cmd/
│   └── breachsafe-evidence/
│       └── main.go
├── internal/
│   ├── build/
│   ├── epackapi/
│   ├── pdf/
│   ├── report/
│   ├── version/
│   └── cli/
├── testdata/
├── go.mod
└── go.sum
```

This is a dependency map, not a file quota. Issue #18 creates only the foundation; later capability
issues add the smallest files their invariants require. No root public package is admitted until a
named external Go caller exists.

## Options

Scores use 1 to 5, multiplied by the stated weight. The maximum is 500.

| Criterion | Weight | A: Go + epack public API | B: cross-language host + official CLI | C: cross-language host + Go adapter | D: extract/fork epack |
|---|---:|---:|---:|---:|---:|
| Runtime/security boundary | 25 | 5 | 3 | 3 | 2 |
| epack API and metadata fidelity | 20 | 5 | 4 | 5 | 5 |
| Delivery simplicity | 15 | 5 | 2 | 1 | 3 |
| Human-report fit | 15 | 3 | 5 | 5 | 3 |
| Consumer contract | 10 | 4 | 4 | 3 | 4 |
| Upgrade/maintenance burden | 10 | 4 | 3 | 2 | 1 |
| Supply-chain footprint | 5 | 3 | 4 | 2 | 1 |
| **Weighted total** | **100** | **440 / 500** | **350 / 500** | **325 / 500** | **295 / 500** |
| **Normalized** |  | **8.8 / 10** | **7.0 / 10** | **6.5 / 10** | **5.9 / 10** |

### A: Go-native compiler over public epack APIs (selected)

**Steelman:** one typed module and release artifact aligns directly with the required upstream
implementation, exposes its full public metadata/error surface, removes runtime binary discovery and
process control, and lets report and pack behavior share one bounded request/result contract.

**Kill shot:** the pre-1.0 dependency brings a large Sigstore/OpenAPI graph, and Go PDF layout must
still prove parity on real reports. This option would fail only if the pinned API cannot satisfy a
required envelope behavior or no maintained Go renderer passes the accepted PDF matrix. Failure
requires a new ADR; there is no silent second path.

### B: Cross-language host invoking the official CLI (rejected)

**Steelman:** uses upstream-produced binaries, isolates implementation details behind a process, and
can use mature report-layout libraries with little drawing code.

**Kill shot:** the product must then own binary discovery, identity/capability checks, argv and
environment safety, bounded output parsing, timeout/cancellation, child cleanup, and a less expressive
CLI metadata contract while shipping two coordinated artifacts.

### C: Cross-language host plus a custom Go adapter (rejected)

**Steelman:** retains mature report-layout libraries while gaining typed epack APIs and a controlled
machine contract.

**Kill shot:** it creates two application implementations, two dependency/release systems, an extra
protocol, and two artifacts solely to avoid moving a still-unbuilt renderer. It has the highest
BreachSAFE-owned integration surface.

### D: Extract or fork epack (rejected)

**Steelman:** provides complete control over API shape, dependency pruning, and release timing.

**Kill shot:** BreachSAFE would own and continuously rebase upstream archive safety, manifest,
canonical hashing, signatures, provenance, registries, remotes, compatibility, and conformance for a
young format. That duplicates the largest and highest-risk surface in the system.

## Pressure-test evidence

All probes live beneath `/tmp/go-pressuretest/`; they are evidence, not product source.

### Pinned authorities

- epack module `v0.3.0`, commit `878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8`.
- Module sum `h1:Q6bpaLcTiVYpaf+en6pudtG9KSwnfHeM7H90TnRfCuc=`.
- `go.mod` sum `h1:tX2qgeVUczsKmE6jGyauJ0VGXUZ8CHZBkrrWHj6KKOo=`.
- epack baseline Go version `1.26.0`.
- Evidence Pack specification/vector commit
  `9b44a84b5fbf23103e0240e148f5678667aa2613`.

### Direct public API probe

An external Go module imported `pack`, `pack/builder`, and public error types. It added a real
QuReddy CycloneDX CBOM and actual Mint-OSCAL POA&M, built the pack, reopened it, and passed
`VerifyIntegrity`. The official v0.3.0 `epack-core` binary independently reported `verified: true`.
Extraction preserved both input SHA-256 values exactly:

```text
CBOM   68c69ec987c435c159f79eba29dacb0284af1df754d498541f9ab8ab3ad8faba
OSCAL  af95138470e6918cc7df7246125895c24eab8e0e60e8bdd6df6e5ed16121d557
```

The probe cross-built with `CGO_ENABLED=0` for Linux amd64 and Windows amd64. Its Darwin arm64
binary was approximately 23 MiB; the official core binary was approximately 19 MiB. On Go 1.26.5,
`go list -m all` resolved 375 modules and `go list -deps .` resolved 535 compiled packages for the
probe. Public pack imports did not pull component, collector, tool, dispatch, catalog, or CLI runtime
packages. Direct API use simplifies architecture; it does not justify a small-dependency claim.

### Upstream qualification

The epack v0.3.0 conformance package reported green with 41 top-level skips when vectors were not
visible. With the pinned vectors visible, 353 subtests passed, four skipped, and three failed. Three
manifest-digest vector files were not executed, one access-policy area was unimplemented, and a
special-file test logged expectations without invoking verification.

The normative sources also conflict on hardlink treatment, an attestation predicate domain, and a
path-segment limit. Therefore this decision supports interoperability only. It does not support a
Level 1, Level 2, or general conformance claim.

### PDF qualification

A temporary Go renderer probe produced a three-page CBOM report and cross-built without CGO. It
proved that a component/grid library is viable, but also showed that table composition and
pagination require more local layout code than a mature flow-layout engine. The output was untagged
and did not establish PDF/A or accessibility. No renderer is accepted until issue #5 executes the
complete real-report matrix.

## Security and correctness rules

- Decode requests strictly; reject unknown fields, duplicate artifact roles, unsafe destinations,
  inconsistent run linkage, excessive depth/count/bytes, and ambiguous favorable states.
- Pass caller `context.Context`; bound rendering, reads, writes, diagnostics, and verification.
- Write within the destination filesystem, reopen and verify, then publish atomically without
  overwriting an existing release.
- Preserve public epack typed error identity and stable BreachSAFE error codes; never classify by
  message string.
- Add an import guard against epack internals and runtime component packages.
- Run pinned vector discovery with asserted counts so missing fixtures and non-executing tests never
  look green.
- Render the PDF once; return digest and size; reuse the same bytes for direct download and pack
  input.
- Keep observed facts visually and semantically separate from governed assurance. No report invents
  a risk, control result, authenticity statement, or compliance verdict.

The accepted design sets these initial ceilings. They are planned contract values, not shipped
behavior. Issue #3 must pressure-test each boundary against the exact selected epack bytes before
issue #18 or any feature issue may describe it as enforced.

| Boundary | Initial ceiling |
|---|---:|
| CLI request document | 1,048,576 bytes; JSON depth 32 |
| Embedded artifact count | 100 |
| One embedded artifact | 104,857,600 bytes |
| Total embedded input and output pack | 536,870,912 bytes |
| Path and segment | 240 and 80 UTF-8 bytes, respectively |
| Archive compression ratio | 100:1 |
| One bounded diagnostic payload | 65,536 bytes |
| Default CLI operation deadline | 5 minutes; cannot be disabled |

The artifact, pack, path, and compression ceilings are at or below the pinned Draft defaults. No
network fetch is in scope. Issue #5 must set separate report-row, text, image, font, and page limits
before renderer implementation.

## Milestones

```text
M0: Go foundation and public epack API proof
  #18 scaffold migration
    -> #6 pinned authorities
    -> #8 minimal API seam
    -> #3 untrusted-input/output security
    -> #10 vectors + exact-byte interoperability

M1: Go single-scan PDF
  #4 CBOM/report contract -> #5 renderer proof -> #19 authorized host integration

M2: composed Evidence Pack handoff
  same CBOM + independently validated Mint POA&M + same PDF -> public epack APIs
    -> Enterprise consumer proof
```

TAO is not a dependency or exit criterion for any milestone.

## Consequences

- The repository ships one Go module and CGO-disabled binaries; there is no dual runtime or hidden
  fallback.
- epack remains an external, pinned dependency and the sole envelope implementation. Its pre-1.0 API
  is isolated but not reimplemented.
- The official core binary and normative vectors provide independent observation in tests.
- Authorized product hosts may consume CBOM, JSON, and PDF outputs. Enterprise entitlement
  controls pack composition and delivery outside this module; common code does not contain tenant
  policy. This PolyForm repository grants no open-source or unrestricted commercial distribution
  right to a separately licensed host.
- The renderer-neutral report model protects consumers from a PDF-library change.
- The archived scaffold is non-runtime reference material only and is removed from active builds,
  workflows, packaging, and releases.
- An unsigned pack proves structural integrity only. Authenticity requires an admitted attestation
  and explicit issuer/subject/trust-root policy at the consuming boundary.
- Revisit this ADR only if a pinned public API cannot meet an accepted requirement, upstream cannot
  close a blocking security/compatibility gap, or the Go PDF matrix fails without a viable library.
  Any replacement requires a new scored ADR.
