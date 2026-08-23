<!-- SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0 -->
# Evidence compiler context and package graph

- **Date:** 2026-08-22
- **State:** Go strategy accepted; foundation and renderer implementation pending
- **Decision authority:** [ADR 0001](../decisions/0001-portable-evidence-pack-envelope.md)
- **Architecture tracker:** [GitHub issue #17](https://github.com/paul007ex/breachsafe-evidence/issues/17)
- **Foundation migration:** [GitHub issue #18](https://github.com/paul007ex/breachsafe-evidence/issues/18)
- **Navigation:** [Documentation index](../README.md)

## Contents

- [One-sentence boundary](#one-sentence-boundary)
- [System context](#system-context)
- [Product workflow and compiler boundary](#product-workflow-and-compiler-boundary)
- [Two product paths, one implementation](#two-product-paths-one-implementation)
- [Ownership and dependency direction](#ownership-and-dependency-direction)
- [Proposed source tree](#proposed-source-tree)
- [Standard output shape](#standard-output-shape)
- [Capability map](#capability-map)
- [Milestone graph](#milestone-graph)
- [Claims and stop rules](#claims-and-stop-rules)

## One-sentence boundary

`breachsafe-evidence` is a Go artifact compiler: it projects observed report facts from an exact
CycloneDX CBOM, optionally admits digest-linked governed facts, renders a PDF when requested, and
uses pinned public epack APIs to produce a verified standard pack; it does not collect, orchestrate,
authorize, assess, or mint OSCAL.

## System context

```mermaid
flowchart LR
    spec["Evidence Pack Draft<br/>specification + vectors"]
    epack["locktivity/epack Go module<br/>public pack APIs"]
    oracle["official epack-core<br/>independent test oracle"]
    producers["external producers<br/>QuReddy / other CBOM producers"]
    mint["Mint-OSCAL<br/>CBOM -> OSCAL POA&M"]
    validator["admitted OSCAL validator<br/>digest-bound result"]
    future["optional future enrichment<br/>Qurum/ETC under a separate contract"]
    compiler["breachsafe-evidence<br/>Go artifact compiler"]
    ux["authorized BreachSAFE host<br/>CBOM / JSON / PDF"]
    enterprise["BreachSAFE Enterprise<br/>entitlement / jobs / storage / trust"]
    tao["TAO<br/>independent orchestration"]

    spec -->|"normative authority"| epack
    epack -->|"pinned public API"| compiler
    producers -->|"exact CycloneDX CBOM"| compiler
    producers -->|"same exact CBOM"| mint
    mint -->|"exact OSCAL POA&M"| compiler
    validator -.->|"validation result tied to OSCAL digest"| compiler
    future -.->|"future governed facts only"| compiler
    compiler -->|"exact PDF"| ux
    compiler -->|"verified standard .epack"| enterprise
    oracle -.->|"verify/extract in tests"| compiler
    tao -.->|"ordinary files at most"| producers
```

The dotted edges are test or external producer relationships, not runtime imports. TAO can be
removed or replaced without changing this module or the `.epack` contract. Full epack component
collection is likewise outside; the Go dependency must not import its internal runtime packages.

## Product workflow and compiler boundary

```text
authorized product workflow
  1. call QuReddy or another producer -> exact CycloneDX CBOM
  2. fan out the same CBOM bytes
       |-> Mint-OSCAL --from cbom      -> exact OSCAL POA&M
       `-> breachsafe-evidence report  -> exact PDF
  3. call breachsafe-evidence pack with exact CBOM + OSCAL + PDF
       `-> public epack APIs           -> verified standard .epack
```

The observed Mint contract is:

```text
mint-oscal poam generate --from cbom scan.cdx.json --extension breachsafe --validate
```

That command's `--validate` performs Mint's in-process semantic checks; authoritative NIST schema
validation remains a separate product-workflow gate. The `breachsafe-evidence` process does not
discover, install, import, or spawn QuReddy, Mint-OSCAL, Qurum, TAO, or another producer. It accepts
their already-produced exact files and any digest-linked governed facts. The enclosing product
workflow sequences these capabilities. This keeps the compiler one Go runtime, allows another
CycloneDX producer to replace QuReddy, and avoids porting or duplicating Mint's policy engine.

## Two product paths, one implementation

```text
STANDALONE REPORT PATH

exact CycloneDX CBOM + optional digest-linked Mint POA&M
        -> validate the admitted CBOM shape and linkage
        -> project source-declared observations and producer assertions
        -> admit Mint-derived risk/control mapping only from the linked POA&M
        -> ReportModel
        -> Go PDF renderer
        -> exact PDF bytes + digest
        -> authorized BreachSAFE product download

ENTERPRISE PACK PATH

exact CBOM + Mint POA&M + independent validation result + same exact PDF
        -> explicit role/run/subject/source-digest linkage
        -> public epack builder
        -> reopen + verify
        -> atomic standard .epack
        -> tenant-scoped Enterprise preservation/download
```

The Enterprise host owns entitlement. The common compiler contains no edition check, tenant model,
job state, storage policy, retention policy, or signing trust decision. This repository is
PolyForm-licensed; a separately licensed host must comply with those terms or use a separately
reviewed integration boundary. No open-source distribution right is implied by the API boundary.

## Ownership and dependency direction

```text
cmd/breachsafe-evidence/main.go
              |
              v
       internal/cli
              |
          |       |
          v       v
 internal/report  internal/build -> internal/epackapi -> public epack packages
          |             ^
          v             |
   internal/pdf -> exact PDF bytes
```

Rules:

- All BreachSAFE packages remain internal until a named external Go caller justifies a reviewed
  public contract.
- `internal/report` has no epack dependency. It projects supported source-declared CBOM observations
  and producer assertions without upgrading their authority. It does not implement Mint's readiness
  registry, readiness rules, risk statements, or control map.
- CBOM wire decoding and schema handling use an admitted maintained Go library; do not create a
  BreachSAFE CycloneDX schema or general parser. The official CycloneDX Go module is the current
  candidate and remains gated by issue #4.
- `internal/build` owns artifact roles, explicit linkage, admitted limits, and composition. It may
  consume exact rendered bytes but does not draw or interpret report content.
- `internal/pdf` depends on `internal/report`, never the reverse.
- `internal/epackapi` is the only package that imports epack and may not import
  `github.com/locktivity/epack/internal/...`.
- `internal/cli` owns the versioned JSON-and-files machine contract and maps it to deterministic
  stdout, stderr, and exit behavior. It does not mirror the epack manifest.
- `main.go` renders one error and exits; it contains no domain behavior.

## Proposed source tree

```text
breachsafe-evidence/
├── cmd/
│   └── breachsafe-evidence/
│       └── main.go
├── internal/
│   ├── build/
│   ├── epackapi/
│   │   └── import_guard_test.go
│   ├── pdf/
│   │   └── <selected-renderer>.go
│   ├── report/
│   ├── version/
│   └── cli/
├── testdata/
│   ├── artifacts/
│   ├── reports/
│   └── evidence-pack-vectors/
├── archive/
│   └── legacy-cli-scaffold/       non-runtime reference snapshot
├── go.mod
└── go.sum
```

This tree shows package ownership, not an instruction to create empty abstractions. Issue #18 seeds
only the module, tiny command, version/help behavior, and gates. Later issues add an internal package
only when a caller and invariant exist. A public package requires a named external Go caller and a
separate contract review.

## Standard output shape

The pack tree is controlled by the pinned specification and epack implementation:

```text
manifest.json
artifacts/
  breachsafe/acquisition/
    <run-id>/qureddy-cbom.cdx.json
  breachsafe/assessment/
    <run-id>/qureddy-poam.oscal.json
    <run-id>/quantum-readiness.pdf
attestations/                         optional standard structure
  <identity-hash>.sigstore.json
```

No custom top-level directory, semantic index, assessment record, validation receipt, workspace,
profile, overlay, TAO object, or BreachSAFE manifest field is admitted. If standard epack metadata
cannot express an accepted requirement, raise it upstream and block the capability pending a new
ADR; do not create a local dialect.

## Capability map

| Capability | Owner | Runtime state | Proof required |
|---|---|---|---|
| Format and normative rules | Pinned Evidence Pack Draft | External | Complete pinned snapshot and vector ledger |
| Pack lifecycle mechanics | Public epack Go packages | Selected | API contract tests plus independent core verification |
| Input bounds and explicit linkage | `internal/build` | Planned M0 | Mismatch, duplicate, malformed, limit, and cancellation tests |
| Human report semantics | `internal/report` | Planned M1 | Versioned model and state-semantic fixtures |
| PDF bytes | selected Go renderer adapter | Candidate not accepted | Text, image, Unicode, table, metadata, and limits matrix |
| CBOM/JSON | QuReddy or another producer | Outside | Exact input digest, CycloneDX version, and producer provenance |
| CBOM wire decoding | official CycloneDX Go module candidate | Candidate not accepted | Real 1.7 CBOM parse/schema/unknown-field/limit matrix under #4 |
| Readiness and control mapping | Mint-OSCAL | Outside | Exact Mint version and CBOM-to-POA&M replay |
| OSCAL validation | Mint semantic checks plus admitted NIST validator | Outside | Results tied to the exact OSCAL digest; scope stated honestly |
| Optional governed enrichment | Qurum/ETC or another interpreter | Future/outside | Separate accepted contract; no M0-M2 dependency |
| Authorized PDF download | BreachSAFE product host | Planned M1 | #19 exact-byte download and license-boundary review |
| Enterprise handoff | Enterprise host | Planned M2 | Tenant-scoped exact-byte preservation and verification |
| TAO orchestration | TAO | Independent | No import/runtime/milestone edge |

## Milestone graph

```text
M0: Go foundation + public epack API proof

#17 accepted architecture
        |
        v
#18 active Go scaffold
        |
        |-> #6 pin spec, vectors, module and sums
        |-> #8 minimal direct public-API seam
        |-> #3 untrusted input/output and archive-security probes
        `-> #10 exact-byte + vector + official-oracle compatibility
        |
        v
M0 exit

M1: single-scan PDF

#4 CBOM/report contract -> #5 Go renderer acceptance -> #19 exact standalone PDF

M2: composed handoff

same CBOM -> Mint POA&M + M1 PDF -> #16 standard pack -> Enterprise consumer proof
```

## Claims and stop rules

- A verified unsigned pack demonstrates structural integrity, not authenticity.
- A signed pack demonstrates only the attestation policy the consumer actually verified.
- Pack integrity cannot establish collection authorization, completeness, semantic correctness,
  same-run correlation, control satisfaction, or compliance.
- Report facts remain observed, governed, or unknown; presentation never upgrades their authority.
- Missing, failed, partial, unavailable, conflicting, and `UNKNOWN` states remain distinct.
- A failed upstream requirement blocks the feature or claim. It never triggers a local pack path.
- A PDF renderer that clips, omits, reshapes unsupported text, or cannot meet an accepted archival or
  accessibility requirement is rejected, even if it produces a syntactically valid PDF.
