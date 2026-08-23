<!-- SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0 -->
# Evidence compiler delivery requirements

ADR 0001 controls architecture. GitHub issues and milestones control delivery. This table is a
reviewable traceability view and never overrides the pinned specification, public epack contract, or
accepted ADR.

[Documentation index](../README.md)

## Contents

- [Boundary](#boundary)
- [Requirements](#requirements)
- [Top-three pressure-test gaps](#top-three-pressure-test-gaps)
- [Milestones](#milestones)
- [Implementation stop rule](#implementation-stop-rule)

## Boundary

```text
QuReddy/producer -> exact CycloneDX CBOM
                         |-> Mint-OSCAL -> exact OSCAL POA&M
                         `-> Go evidence compiler -> exact PDF

exact CBOM + OSCAL + same PDF -> Go evidence compiler -> verified standard .epack

collection, orchestration, authorization, interpretation, OSCAL generation,
tenancy, storage, retention, entitlement, and signing trust policy remain outside
```

## Requirements

| ID | Requirement | Owner | Milestone | Issue | Acceptance proof |
|---|---|---|---|---|---|
| ARC-001 | Implement one Go 1.26.0 module/CLI; do not retain a second runtime or implementation. | Architecture | M0 | #17, #18 | Active source/config/workflow scan plus supported-target build. |
| ARC-002 | Treat the pinned Evidence Pack Draft as normative and epack as a replaceable implementation. | Architecture | M0 | #6, #10 | Pin and compatibility record identify both authorities separately. |
| ARC-003 | Keep TAO outside packages, runtime, schemas, API, artifacts, and milestone edges. | Architecture | M0 | #7, #11 | Import/tree/doc/issue audit. |
| ARC-004 | Accept already-produced files; perform no collection, Mint invocation, or assessment orchestration. | Composition | M0 | #8 | Machine-contract and source audit. |
| ARC-005 | Add no local manifest, path policy, hash, ZIP, verifier, extractor, merger, signer, workspace, registry, remote, or fallback. | Architecture | M0 | #8, #9 | Dependency/source/API audit. |
| ARC-006 | Keep BreachSAFE packages internal until a named external Go caller requires a reviewed public contract. | Architecture | M0 | #17, #18 | Package tree and import-consumer audit. |
| FND-001 | Move the inherited scaffold out of active source, tests, packaging, workflows, and releases before product code. | Foundation | M0 | #18 | Active-tree search and workflow inventory. |
| FND-002 | Pin Go, epack version/sums/commit, and absence of unexpected replace/workspace/vendor state. | Foundation | M0 | #18 | `go env`, module JSON, download JSON, `go mod verify`. |
| FND-003 | Keep `cmd/breachsafe-evidence/main.go` a tiny error/exit boundary. | Foundation | M0 | #18 | Import/source test; help/version black-box proof. |
| API-001 | Import only supported public epack packages through one minimal compatibility seam. | epack seam | M0 | #8 | Import guard and dependency graph. |
| API-002 | Use upstream builder/open/read/verify/merge/sign behavior rather than wrappers that recreate pack semantics. | epack seam | M0 | #8 | API contract tests and source review. |
| API-003 | Preserve upstream typed error identity and expose stable bounded BreachSAFE result/error codes. | API/CLI | M0 | #8 | Table and black-box error matrix. |
| API-004 | Pass caller context, enforce strict limits, and clean temporary outputs on cancellation/failure. | API/CLI | M0 | #3, #8 | Limit, timeout, cancellation, and cleanup tests. |
| API-005 | Reopen and verify output before atomic no-clobber publication. | Composition | M0 | #3, #8 | Tamper, existing-target, partial-write, and cross-filesystem tests. |
| API-006 | Version the JSON-and-files machine contract, including schema, stdout/stderr, exit codes, compatibility, overwrite, and atomic-output behavior. | Contract/CLI | M0 | #8, #18 | Golden contract, black-box stream, exit-code, and compatibility tests. |
| CON-001 | Pin the complete approved Draft specification/vector snapshot by commit and per-file digest. | Compatibility | M0 | #6 | Offline snapshot inventory and REUSE proof. |
| CON-002 | Discover applicable vectors from the pinned tree and assert counts. | Compatibility | M0 | #10 | Machine-readable discovered/executed ledger. |
| CON-003 | Report pass, fail, skip, and non-executing separately; only executed passes count. | Compatibility | M0 | #10 | Deliberate missing-vector and log-only negative controls. |
| CON-004 | Make no Level 1, Level 2, or general conformance claim while blockers remain. | Claims | M0 | #10 | Documentation and release-metadata claim audit. |
| SEC-001 | Enforce ADR 0001 numeric ceilings for request bytes/depth, artifact count/size/total, paths, compression, diagnostics, and deadline. | Security | M0 | #3, #8 | Exact-boundary, over-boundary, cancellation, and resource-accounting tests. |
| SEC-002 | Independently test actual epack behavior for traversal, collision, reserved paths, links/special entries, bombs, source mutation, tampering, and extraction. | Security | M0 | #3, #10 | Exact-version adversarial report. |
| SEC-003 | Never treat unsigned integrity as authenticity or either as authorization, meaning, or compliance. | Claims | All | #3, #5, #16 | Negative attestation tests and wording audit. |
| SEC-004 | Admit separate numeric report-row, text, image, font, and page ceilings before renderer implementation. | Reporting security | M1 | #5 | Accepted limit table plus exact-boundary render tests. |
| ART-001 | Preserve exact caller-supplied CBOM, JSON, OSCAL, and PDF bytes. | Composition | M0/M2 | #10, #16 | Pre/post SHA-256 equality. |
| ART-002 | Use only standard upstream manifest, artifact, provenance, and attestation structures. | Composition | M0 | #8, #10 | Archive tree and manifest-field observation. |
| ART-003 | Require explicit run, subject, producer, and source-digest linkage before cross-artifact claims. | Producer/consumer contract | M2 | #16 | Matched/mismatched/unknown fixture matrix. |
| CBOM-001 | Admit CycloneDX CBOM as the first report source and test the exact QuReddy 1.7 shape. | Report package | M1 | #4 | Real-artifact projection fixture plus schema/version/limit negatives. |
| CBOM-002 | Prefer the official maintained CycloneDX Go module; add no BreachSAFE CBOM schema or general wire parser. | Report package | M1 | #4 | Dependency/API review and source audit. |
| CBOM-003 | Distinguish source-declared observations from producer assertions in the CBOM and preserve the exact input bytes separately from the projection. | Report package | M1 | #4, #5 | Digest proof plus field-level provenance fixtures. |
| OSC-001 | Run Mint-OSCAL outside this process against the same exact CBOM and preserve its exact POA&M bytes. | Producer workflow | M2 | #16 | Versioned command replay and pre/post digest equality. |
| OSC-002 | Do not duplicate Mint's classification registry, derived readiness rules, risk statements, producer cross-check, or control map in Go. | Report package | M1 | #4, #5 | Source audit plus matching/conflicting producer-assertion fixtures. |
| OSC-003 | Treat Mint semantic checks and authoritative NIST schema validation as separate results tied to the OSCAL digest. | Producer workflow | M2 | #16 | Validator identity/scope/result record and negative OSCAL fixture. |
| RPT-001 | Define an immutable, versioned, source-neutral internal report model with no renderer or producer implementation types. | Report package | M1 | #4, #5 | Internal API and consumer-contract tests. |
| RPT-002 | Select a maintained, license-compatible Go PDF library only after the real acceptance matrix passes. | Reporting | M1 | #5 | Pinned dependency review and executed scorecard. |
| RPT-003 | Distinguish observation, governed assurance, failure, partial, timeout, cancelled, unavailable, conflicting, and `UNKNOWN`. | Reporting | M1 | #4, #5 | Fixture and extracted-text assertions. |
| RPT-004 | Render long, empty, Unicode, adversarial, large-table, and multipage cases without clipping, overlap, omission, or unsafe fetch. | Reporting | M1 | #5 | Page-image review, text extraction, and resource-bound tests. |
| RPT-005 | Render once and reuse the exact PDF byte sequence for standalone download and pack input. | Reporting | M1 | #5, #16 | Digest equality across both consumers. |
| RPT-006 | Record tagged-PDF, PDF/A, accessibility, font/shaping, metadata, link/bookmark, and encryption limits before renderer acceptance. | Reporting | M1 | #5 | Capability matrix with PASS/FAIL/NOT SUPPORTED. |
| UX-001 | Keep the browser UI as the live HTML surface; do not generate standalone HTML initially. | `breachsafe-ux` | M1 | UX #99 | UI and route contract test. |
| UX-002 | Keep CBOM and producer JSON authoritative and byte-identical while adding PDF download. | `breachsafe-ux` | M1 | UX #99 | Existing and new download digest tests. |
| LIC-001 | Do not copy or distribute this PolyForm implementation under an open-source host license; require compatible terms or a separately reviewed boundary. | Product integration | M1 | #18, #19 | License inventory, dependency graph, distribution review, and `reuse lint`. |
| CMP-001 | Compose the exact CBOM, Mint POA&M, and same PDF through public epack APIs. | Integration | M2 | #16 | End-to-end exact-byte pack proof. |
| CMP-002 | Independently validate the Mint POA&M before composition; pack integrity and Mint semantic checks are not authoritative OSCAL conformance. | Producer workflow | M2 | #16 | Validator record tied to exact digest. |
| CMP-003 | Keep Enterprise tenancy, job lifecycle, storage, retention, entitlement, and trust policy outside this repository. | Enterprise host | M2 | #16, EnXemble #274 | Tenant-scoped consumer proof. |
| REL-001 | Ship supported CGO-disabled binaries with checksums, SBOM, vulnerability/license evidence, provenance, and exact module/package graph counts. | Release | M0 | #18 and release issue | Cross-build, graph audit, and release dry-run. |
| REL-002 | License all BreachSAFE-owned evidence files under PolyForm Noncommercial 1.0.0; preserve third-party licenses and historical grants. | Release | All | #18 | `reuse lint`, NOTICE, provenance and dependency-license inventory. |

## Top-three pressure-test gaps

| Gap | Steelman | Kill shot | Required pressure test | Exit rule |
|---|---|---|---|---|
| G1: Normative compatibility | The selected engine already builds and verifies real packs. | Conflicting clauses, missing vectors, skips, and log-only tests prevent a conformance claim. | Discover and execute every applicable pinned vector against the exact module and independently observe with the official core binary. | All applicable cases execute and pass, or the affected claim stays blocked with upstream disposition. |
| G2: Pre-1.0 API and dependency boundary | Direct packages remove the runtime process boundary and expose typed behavior. | API churn and a large Sigstore/OpenAPI graph can create upgrade and supply-chain risk. | Compile an external consumer, pin sums/commit, inspect imports/modules/licenses/vulnerabilities, enforce import guards, cross-build, and compare official-core behavior. | One contained seam passes; no internal/runtime package enters; every dependency exception is issue-linked. |
| G3: Cross-artifact meaning and report truth | Exact CBOM, OSCAL, and PDF fit naturally in one standard pack. | Integrity cannot prove same-run correlation, governed interpretation, completeness, or an honest PDF. | Run real and deliberately mismatched artifact sets through linkage validation, report rendering, direct epack APIs, independent OSCAL validation, and a separate consumer. | Only explicitly linked governed facts support claims; mismatch and non-success states never render favorably. |

## Milestones

| Milestone | Closed loop | Exit evidence |
|---|---|---|
| M0: Go foundation and epack API proof | Given exact caller artifacts, build and independently inspect a verified standard pack with no local pack mechanics. | Active Go scaffold, pinned authorities, import/dependency gates, vector ledger, adversarial matrix, exact-byte round trip, official-core observation. |
| M1: Go single-scan PDF | Given one exact CycloneDX CBOM and an optional digest-linked Mint POA&M, render one honest PDF usable standalone and unchanged in a pack without duplicating Mint policy. | CBOM-library review, model contract, state semantics, text/page-image matrix, limits, provenance, and digest proof. |
| M2: composed Evidence Pack handoff | Given the same exact CBOM, independently validated Mint POA&M, and shared PDF, produce a standard pack a separate Enterprise consumer preserves and verifies. | Cross-repository fixture, mismatch tests, exact-byte storage/download, independent verification and OSCAL record. |

## Implementation stop rule

No report or pack behavior starts until issue #18 lands the active Go foundation. The
`breachsafe-epack-go` skill is available on `breachsafe-common` `main` through issue #16 / PR #17.
There is no temporary alternate implementation while the foundation gate is open.
