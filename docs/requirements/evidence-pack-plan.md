<!-- SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0 -->
# Evidence compiler delivery requirements

[ADR 0002](../decisions/0002-use-pinned-epack-core-process-boundary.md) controls architecture.
GitHub issues and milestones control delivery. This matrix provides traceability and does not
override the pinned specification, official ePack behavior, or accepted ADR.

[Documentation index](../README.md)

## Contents

- [Boundary](#boundary)
- [Requirements](#requirements)
- [Top three pressure-test gaps](#top-three-pressure-test-gaps)
- [Milestones](#milestones)
- [Implementation stop rule](#implementation-stop-rule)

## Boundary

```text
external QuReddy -> exact CBOM -----+
external Mint -> exact OSCAL -------+-> authorized host request
Go report -> exact PDF -------------+          |
                                                v
                                  breachsafe-evidence admission
                                                |
                                  pinned epack-core build + verify
                                                |
                                  atomic .epack + machine receipt

authorization, producer invocation, tenants, jobs, storage, retention,
entitlement, TAO, and signing trust policy remain outside
```

## Requirements

| ID | Requirement | Milestone | Issue | Acceptance proof |
|---|---|---|---|---|
| ARC-001 | Use one Go 1.26 first-party implementation and a pinned official components-disabled core executable. | M0 | #17, #18 | Active tree, binary identity, and supported build proof. |
| ARC-002 | Treat the pinned Draft as normative and official ePack as its selected implementation. | M0 | #6, #10 | Separate pins and compatibility claims. |
| ARC-003 | Keep TAO outside source, runtime, schemas, artifacts, and milestone edges. | M0 | #7, #11 | Source, container, docs, and non-TAO fixture audit. |
| ARC-004 | Accept already-produced files; invoke no scanner, Mint, orchestrator, or control plane. | M0 | #8 | Process and dependency audit. |
| ARC-005 | Add no BagIt, custom manifest, ZIP, pack digest, verifier, extractor, merger, signer, workspace, registry, or fallback. | M0 | #8, #9 | Source and dependency search plus standard pack inspection. |
| FND-001 | Keep the inherited Python scaffold historical-only and absent from active build, tests, CI, package, image, and release. | M0 | #9, #18 | Active path and release-content audit. |
| FND-002 | Establish the minimal Go module, help/version command, and enforced gates before product behavior. | M0 | #18 | Local and GitHub checks. |
| PIN-001 | Pin core version, commit, platform SHA-256, release source, license/notice, SBOM/provenance evidence, component state, and spec commit. | M0 | #6 | Machine lock record and failure tests. |
| PIN-002 | Never download a runtime binary or resolve a moving version/branch. | M0 | #3, #6 | Networkless run and source audit. |
| PRC-001 | Invoke an absolute approved executable with no shell, fixed argv, controlled environment and working directory, caller context, and bounded diagnostics. | M0 | #3, #8 | Black-box argv/env/cancel/output matrix. |
| PRC-002 | Map child start, cancellation, exit, malformed output, verify, and publication failures to stable BreachSAFE codes without parsing human messages. | M0 | #3, #8 | Golden error and exit matrix. |
| PRC-003 | Version request/receipt JSON, stdout/stderr behavior, compatibility policy, no-clobber semantics, and separate semantic-pack versus exact-file digests. | M0 | #8 | Golden codec and black-box CLI stream/exit tests pass. |
| SEC-001 | Enforce numeric request, artifact, total, name/path, diagnostic, deadline, process, and output limits. | M0 | #3 | Request byte/depth and artifact/pack exact-boundary plus one-unit-over tests. |
| SEC-002 | Copy each caller artifact once into private bounded staging while hashing; pass only that copy to ePack. Reject missing/duplicate roles, digest mismatch, unsafe names, cancellation, tamper, truncation, and output collision. | M0 | #3, #10 | Source-swap race and negative matrix with cleanup assertions. |
| SEC-003 | Build in one private same-filesystem attempt, run official integrity verification, bound and hash the output, remove pre-commit state, then atomically publish without replacing a destination. | M0 | #3, #8 | Stage-failure, cleanup, limit, exact-hash, and no-clobber tests. |
| SEC-004 | Keep integrity, signature validity, trusted identity, authorization, meaning, completeness, and compliance separate. | All | #3, #5, #16, #20 | Result schema and wording audit. |
| ART-001 | Preserve exact caller CBOM, OSCAL, and PDF bytes. | M0, M2 | #10, #16 | Pre/post SHA-256 equality after official extraction and download. |
| ART-002 | Use only standard upstream manifest, artifact, provenance, and attestation structures. | M0 | #8, #10 | Archive tree and manifest observation. |
| ART-003 | Keep the deterministic path-free BreachSAFE attempt receipt outside the pack in M0. | M0 | #8 | Tree inspection, exact golden output, and path-absence test. |
| CON-001 | Pin applicable vectors and assert discovery and executed outcome counts. | M0 | #6, #10 | Machine vector ledger. |
| CON-002 | Report pass, fail, skip, missing, and non-executing separately; make no general conformance claim while blockers remain. | M0 | #10 | Negative discovery controls and docs audit. |
| CTR-001 | Prove the selected path in a non-root, networkless, read-only, capability-free, resource-bounded container. | M0 | #3, #10 | Container run and structure tests. |
| CTR-002 | Assemble a copy-only scratch image from qualified bytes with root-owned 0555 sibling binaries, exact attribution, numeric nonroot execution, one private output seed, and no shell, package manager, runtime fetch, or image push. | M0 | #10 | Fail-closed context tests, byte-reproducible OCI exports, exact config/tree inspection, and hardened real-artifact run. |
| RPT-001 | Project only admitted source observations and optional governed facts into a renderer-neutral internal report model. | M1 | #4 | Field-level provenance and state fixtures. |
| RPT-002 | Select a maintained license-compatible Go PDF library through a scored real-report test. | M1 | #5 | Dependency and rendered-output matrix. |
| RPT-003 | Preserve missing, partial, failed, conflicting, and `UNKNOWN` states; do not duplicate Mint policy. | M1 | #4, #5 | Model, source, and extracted-text tests. |
| RPT-004 | Prove pagination, long tables, Unicode/fonts, metadata, adversarial content, page images, extracted text, and declared PDF/A/accessibility limits. | M1 | #5 | Render inspection record. |
| RPT-005 | Render once and reuse exact PDF bytes for standalone download and pack input. | M1, M2 | #5, #16, #19 | Digest equality across paths. |
| UX-001 | Keep the browser UI as live HTML; add no standalone HTML exporter in M1. | M1 | UX #99 | Host route and source audit. |
| UX-002 | Integrate through a reviewed binary/files contract without copying PolyForm code into an incompatible host license. | M1 | #19 | Distribution and REUSE review. |
| OSC-001 | Run Mint outside this process and record exact version, command, options, input/output digests, and semantic result. | M2 | #16 | Reproducible producer record. |
| OSC-002 | Require Mint or an accepted governed attestation to identify the exact source CBOM digest before a derivation claim. | M2 | #16, Mint #126 | One-byte mismatch and independent link verification. |
| OSC-003 | Treat Mint semantic checks and independent OSCAL validation as separate digest-bound results. | M2 | #16 | Validator identity, scope, and negative fixture. |
| ENT-001 | Keep authorization, tenant/job state, storage, retention, entitlement, and signing trust in the Enterprise host. | M2 | #16, EnXemble #274 | Tenant-scoped consumer proof. |
| SIG-001 | Admit signing only after identity, custody, transparency/offline, trust-root, expiry/revocation, and authorization policy is accepted. | M3 | #20 | ADR plus positive and negative trust matrix. |
| REL-001 | Ship supported CGO-disabled coordinator binaries with checksums, SBOM, vulnerability/license evidence, and provenance. | M0 | #18 | Release dry-run and cross-build. |
| REL-002 | Do not distribute an image or bundle while the admitted official core has release-blocking binary-mode vulnerability findings. | M0 | #31 | Supported-platform scan with pinned tool/database evidence and complete requalification of an official fixed release. |
| LIC-001 | Cover all first-party files with PolyForm Noncommercial and preserve every third-party license and historical grant. | All | #18 | `reuse lint`, NOTICE, provenance, and release inventory. |
| LIC-002 | Preserve and ship complete reviewed attribution for every dependency compiled into the redistributed official core; top-level ePack LICENSE/NOTICE alone are insufficient. | M0 | #32 | Module inventory reconciled to license texts/notices and release contents. |

## Top three pressure-test gaps

| Gap | Strongest case | Kill shot | Exit rule |
|---|---|---|---|
| G1: cross-artifact derivation | Exact CBOM, OSCAL, and PDF fit in one standard pack with stable digests. | Pack integrity does not prove Mint derived the OSCAL from the included CBOM; current output lacks the source digest. | Mint #126 or an accepted governed attestation supplies a deterministic exact-byte link; mismatch tests fail closed. |
| G2: binary/process supply chain | The official core gives the thinnest first-party pack implementation and passed the hardened run. | Runtime identity, argv/env safety, cancellation, resource control, vulnerabilities, dependency attribution, diagnostics, and release provenance become BreachSAFE responsibilities. | #3, #6, #8, #10, #31, and #32 pass with a reproducible immutable image, no runtime fetch or shell, no release-blocking core finding, and complete attribution. |
| G3: normative compatibility | Official ePack builds and verifies real packs and rejects actual tampering. | Conflicting clauses, undiscovered vectors, skips, missing input, and non-executing tests prevent a conformance claim. | Applicable vector outcomes execute and pass, or the affected claim remains explicitly blocked with upstream disposition. |

## Milestones

| Milestone | Closed loop | Exit evidence |
|---|---|---|
| M0: seal exact artifacts | Given exact existing CBOM, OSCAL, and PDF files plus expected hashes, publish a verified standard pack or no output. | Go foundation, binary/spec pins, bounded process seam, exact-byte official extraction, adversarial matrix, reproducible scratch image, vulnerability and attribution clearance, GitHub gates. |
| M1: one honest PDF | Given one exact CBOM and optional governed facts, render one Go PDF usable standalone and unchanged in a pack. | Report contract, renderer scorecard, text/page-image proof, limits, field provenance, exact digest. |
| M2: authorized handoff | Given M0, M1, and exact source-derivation proof, Enterprise stores, retrieves, independently verifies, and re-hashes the pack. | Cross-repository matched/mismatch fixtures, OSCAL validation, authorization and exact-byte consumer proof. |
| M3: signing and trust | Given an accepted identity/trust policy, sign and verify under positive and negative trust conditions. | Custody, transparency/offline, trust-root, rotation/revocation, authorization, and audit evidence. |

## Implementation stop rule

Issue #7 and its superseding documentation PR must land before issue #18 changes active code. The
foundation in issue #18 must land before issue #8 adds pack behavior. A failed official-core
requirement blocks the feature or triggers ADR 0002's revisit sequence; there is no temporary
alternate implementation. Issues #31 and #32 block image or bundle distribution even when every
image-structure and runtime test is green.
