<!-- SPDX-License-Identifier: Apache-2.0 -->
# 0001 — Adopt upstream `epack` as the sole Evidence Pack implementation

- **Date:** 2026-08-22
- **Status:** Proposed — blocked on #6, #10, and the TAO/full-`epack` gate #11
- **Deciders:** BreachSAFE maintainers
- **PR / issue:** #1, #2, #5, #6, #10, #11; BreachSAFE-TAO #29
- **Revision:** Rejects the unmerged BagIt and custom-pack drafts; corrected after conformance,
  upstream-API, and TAO-boundary review

## Context

BreachSAFE needs two related deliverables without duplicating an evidence format:

1. OSS/UX and Pro-Lite users need useful standalone exports, initially a QuReddy CBOM and a
   single-scan PDF.
2. Enterprise needs a portable release containing the exact CBOM, standard collector/provenance
   metadata, a governed OSCAL projection, and the same PDF, with signing and governed storage added
   later.

The portable envelope is plumbing, not the product's evidence semantics. Upstream `epack` is the sole
Evidence Pack implementation dependency: BreachSAFE does not own or wrap a competing pack builder,
manifest model, path validator, canonicalizer, digester, verifier, extractor, merger, signer,
component runtime, lockfile, registry, or remote protocol. Conversely, `epack` does not authorize a
tenant-scoped scan, determine honest domain coverage, interpret evidence, construct the BreachSAFE
report, or make compliance claims.

The [Evidence Pack v1 specification](https://evidencepack.org/spec.html) defines a ZIP envelope with
`manifest.json`, `artifacts/`, and optional `attestations/`. The Apache-2.0
[`locktivity/epack`](https://github.com/locktivity/epack) project publishes public Go packages, the
full `epack` CLI, and an official reduced `epack-core` binary whose collection and
component-execution features are disabled. Version 0.3.0 has no Python API, so this Python 3.14
project invokes the published CLI directly. That process boundary is not a second pack API: it only
selects an upstream command, supplies literal inputs, and consumes upstream exit status/JSON.

The normative source is the separate Apache-2.0
[`locktivity/evidence-pack`](https://github.com/locktivity/evidence-pack) repository: `spec/v1/` plus
the applicable `test-vectors/`. Its governance document explicitly makes tools such as `epack`
non-normative. On 2026-08-22 the specification identified itself as Version 1.0, Status Draft, the
vector set reported Version 1.0, and the repository exposed no release or tag. The evaluated commit
was `9b44a84b5fbf23103e0240e148f5678667aa2613`; implementation must deliberately pin a reviewed commit
rather than follow `main`.

The full `epack` project is not merely a ZIP utility. It also supplies component protocols, config
and lock resolution, verified dispatch, collection limits, artifact staging, tool receipts,
provenance, signing, diff/merge, and remotes. That materially overlaps TAO's planned lower execution
layer. It does not supply TAO's Mission/ExecutionGrant separation, tenant and scope authorization,
durable provider-neutral lifecycle, honest coverage/error semantics, or governed interpretation
boundary. Issue #11 and
[`BreachSAFE-TAO` #29](https://github.com/paul007ex/BreachSAFE-TAO/issues/29) must therefore decide the
ownership seam before either project builds duplicate machinery.

This ADR rejects the earlier BagIt choice before it merged. BagIt would require a second archive and
integrity model beside `.epack`; it is not a fallback for this product. The current worktree
demonstrates the duplication to remove: BagIt and the local semantic layer each hash and validate the
same artifacts already handled by `epack`.

### Product and licensing boundary

`breachsafe-evidence` remains the standalone Apache-2.0, source-neutral assembly/reporting library.
It may accept an already-produced OSCAL document as opaque caller-supplied input, but it does not
generate or interpret OSCAL and does not depend on Mint-OSCAL.

- **OSS/UX and Pro-Lite:** expose CBOM and ReportLab PDF downloads. Producer-native JSON may remain a
  separate export, but is not bundled unless it is provably from the same acquisition.
- **Enterprise execution control:** authenticated scope and fail-closed authorization stay outside the
  envelope and are added only when remote or multi-tenant execution requires them. They are never a
  second pack format, manifest, lockfile, profile, or default artifact.
- **Qurum/ETC:** owns governed interpretation. OSCAL follows an `InterpretationResult` with assessment
  and control context; direct CBOM-to-Mint conversion is interoperability evidence, not an
  auditor-grade assurance claim.
- **Enterprise/Prowler:** owns initiating workflow, tenancy-aware persistence, retention, and download
  UX. It preserves exact source packs and projections; it is not the execution, interpretation, or
  portable-envelope authority.
- **`breachsafe-evidence`:** owns only capabilities absent from `epack`: the source-neutral
  BreachSAFE report input model and optional ReportLab PDF renderer. A minimal Python command runner
  may locate the pinned upstream executable, pass literal arguments, enforce the caller's process
  timeout, and relay upstream JSON/errors; it must not reinterpret or reproduce pack behavior.

The external `.epack` is the only pack authority. TAO's logical `TAOEvidencePack` is not ported into
this design as an archive, manifest, profile, or default artifact. If a future service needs a TAO
run record, it remains external orchestration state unless a concrete portable-evidence requirement
proves an additional artifact necessary. Changing TAO ownership still requires a cross-repository ADR
superseding TAO ADR-0003. A standalone CBOM or PDF remains an export, not a partially complete
Enterprise release.

### Target architecture

```text
optional Enterprise identity/policy context
                │
                ▼
authenticate → authorize bounded execution
                │
                ▼
full epack: frozen lock/sync → collector execution → acquisition.epack
                │
                ├──────────────► exact CBOM ─► OSS/UX CBOM + PDF exports
                │
                ▼
Qurum/ETC governed InterpretationResult
       ├──────────────► Mint-OSCAL projection ─► validated OSCAL
       └──────────────► frozen ReportModel ─────► ReportLab PDF
                │
                ▼
epack build derived pack → epack merge with acquisition pack
                │             (exact bytes + source-pack digest provenance; no nested archive)
                ▼
signed final release.epack → Prowler storage/download consumer
```

The illustrative merged single-run release uses only specification-defined top-level entries. Merge
prefixes artifact paths with their source streams:

```text
manifest.json
artifacts/
  breachsafe/acquisition/
    <run-id>/qureddy-cbom.cdx.json
  breachsafe/assessment/
    <run-id>/qureddy-poam.oscal.json
    <run-id>/quantum-readiness.pdf
attestations/                       # present only when a later signed-pack flow adds it
  <8-char-identity-hash>.sigstore.json
```

No BreachSAFE index or assessment-record artifact is added by default. The real CBOM already carries
scan ID, target, timing, status, attempts, tools, and findings. The standard manifest carries exact
artifact paths/digests/sizes, schema and collection metadata, collector
source/version/commit/binary digest, merge provenance, and attestations. OSCAL carries governed
assurance and the PDF carries human presentation. Unknown custom fields must never be added to
`manifest.json`.

### Direct integration and canonical form

Do not introduce an `EvidenceWorkspace`, `WorkspaceBuilder`, `EpackEngine`, pack façade, Python
manifest model, or Python build/verify/merge request/result hierarchy. Those duplicate `epack`'s
public CLI and Go API. The canonical persisted objects are the packs emitted by `epack`; an extracted
directory is only an upstream-produced view. Source-pack digests in standard merge provenance make
the stage-to-release lineage explicit.

The Python boundary is a direct invocation, not another pack domain:

```text
existing CBOM / generated OSCAL / generated PDF
                         |
                         v
          literal upstream epack CLI arguments
                         |
                         v
       epack build / verify / merge / sign / extract
                         |
                         v
               upstream .epack + JSON result
```

The caller chooses ordinary `stream`, `--source`, and `--file` values required by the product and
passes them directly to `epack`; `epack` validates paths, reads sources, creates directories and
`manifest.json`, computes digests, writes atomically, verifies, merges, signs, and extracts. Python
does not repeat those checks or post-process the archive. Process integration is limited to binary
pin/capability checks, `shell=False`, a minimal environment, timeout/cancellation, bounded output,
and lossless relay of the upstream machine-readable result.

Generated OSCAL and PDF files may live briefly in a standard-library `TemporaryDirectory`, but that
directory is a private producer detail, not a public pack abstraction and not a copied artifact tree.
Existing producer artifacts are passed directly to `epack`. Directory export, verification, and
final enrichment use `epack extract`, `epack verify`, and `epack merge` without local equivalents.

### Extension admission policy

Evidence Pack v1 is the normative format authority and `epack` is the sole implementation authority
for every capability it supplies. BreachSAFE adds nothing to those layers merely to mirror internal
concepts, improve API aesthetics, or create a fallback.

Before proposing any custom artifact, schema, profile, overlay, manifest field, or protocol:

1. identify a concrete customer capability or assurance requirement, not an architecture preference;
2. prove the requirement cannot be represented by an existing standard artifact (CBOM, OSCAL, PDF),
   `epack` source/artifact metadata, component/tool result, profile/overlay, provenance, or attestation;
3. keep workflow-only facts such as tenant jobs, authorization decisions, idempotency, and
   cancellation outside the portable pack unless portability is itself required;
4. request the capability upstream first; do not add a local pack implementation while that request
   is viable;
5. require a separate ADR/issue, versioned schema, independent consumer, compatibility tests, and a
   removal/supersession rule before admitting a BreachSAFE-specific extension.

The M0 extension budget is zero. The only BreachSAFE-created content is the exact domain output that
`epack` does not create—CBOM, governed OSCAL, and PDF. Every envelope and lifecycle operation uses
unmodified upstream `epack` behavior and standard manifest/provenance/attestation structures.

### Upstream reference policy

Do not copy the rendered website or clone the complete `epack` implementation into this repository.
Documentation links alone are also insufficient for an offline, repeatable conformance gate.

The approved reference shape is an allowlisted, byte-for-byte third-party snapshot under
`third_party/evidence-pack/`, containing only:

```text
UPSTREAM.json                 # BreachSAFE provenance: URL, commit, date, versions, file hashes
LICENSE                       # unmodified upstream Apache-2.0 text
NOTICE                        # unmodified upstream attribution
GOVERNANCE.md
CONFORMANCE.md
CHANGELOG.md
SECURITY.md
TRADEMARKS.md
spec/v1/
test-vectors/
```

Do not import upstream profiles, samples, images, website assets, collectors, or implementation code
without a separate decision. Preserve upstream notices and file licensing through `REUSE.toml`; never
apply BreachSAFE copyright headers to copied material. An audited update command fetches into `/tmp`,
checks the requested commit, copies only the allowlist, regenerates hashes, and produces a reviewable
diff. Local edits to the snapshot are forbidden: fixes are proposed upstream or carried as clearly
separate BreachSAFE compatibility notes.

The human-readable architecture and ownership view lives in
[`docs/architecture/evidence-pack-context.md`](../architecture/evidence-pack-context.md). It is
BreachSAFE-authored explanation, not a replacement for the normative upstream text.

## Envelope/platform options (A–F scored)

Scores are 1–5, higher is better. Weights reflect the current priority: direct fit, extensibility,
and clean licensing are ×3; control, effort/TCO, portability, and ecosystem are ×2. Maximum is 85.

| Option | Fit ×3 | Ext. ×3 | License ×3 | Control ×2 | Effort ×2 | Portability ×2 | Ecosystem ×2 | Total |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| **A — Build a custom Python envelope** | 3 | 5 | 5 | 5 | 1 | 2 | 1 | **57/85** |
| **B — Adopt BagIt plus a custom semantic manifest** | 3 | 4 | 4 | 4 | 3 | 3 | 4 | **61/85** |
| **C — Use only upstream `epack-core` through its published CLI/API** | 5 | 3 | 5 | 3 | 4 | 4 | 2 | **65/85** |
| **D — Adopt full upstream `epack`; use `epack-core` for reduced deployments** | 5 | 5 | 5 | 3 | 4 | 4 | 3 | **73/85** |
| **E — Fork and strip `epack`** | 4 | 4 | 5 | 4 | 2 | 4 | 2 | **63/85** |
| **F — Make Prowler the pack platform** | 2 | 3 | 5 | 3 | 2 | 2 | 5 | **54/85** |

**Selected architecture: D; release admission remains pending #11 and the conformance gates.** Full
`epack` removes more planned TAO duplication than `epack-core` alone. `epack-core` remains the
official components-disabled build/verify binary for OSS/UX deployments that do not collect through
the component runtime.

## Steelman

- **Best case for A:** a native Python implementation could expose the ideal API, support every target
  platform, and evolve exactly with BreachSAFE's needs.
  **Why it still loses:** it makes BreachSAFE permanently own security-sensitive archive, path,
  canonicalization, checksum, and attestation code. It also starts with no independent verifier and
  conflicts with the requirement to minimize new code.
- **Best case for B:** BagIt RFC 8493 is mature, implementation-independent, preserves arbitrary
  payloads, and its Python package works on Python 3.14.
  **Why it still loses:** its canonical object is a directory, not an Evidence Pack archive. Meeting
  the product requirement would add a proprietary semantic manifest and later wrap or translate the
  bag, leaving two integrity models and repeated hashing. BagIt is out; failure of `epack` requires a
  new architecture decision, not silent fallback.
- **Best case for C:** the reduced engine is the smallest operational dependency and already handles
  build, verify, extract, merge, and signing without admitting third-party component execution.
  **Why it now loses overall:** it solves the envelope but leaves BreachSAFE to recreate component
  locks, verified dispatch, collection, receipts, provenance, and remotes already present upstream.
- **Best case for D:** one upstream platform can own component acquisition through final portable
  release, with lock/frozen execution, provenance-preserving merge, signing, and remotes.
  **Risk to prove:** the project is young, component execution is not a security sandbox, and
  collect-time output plus post-collection OSCAL/PDF enrichment needs an explicit stage-pack/merge
  lifecycle. BreachSAFE authorization must wrap—not be delegated to—the runtime.
- **Best case for E:** a fork would retain the proven format code while giving BreachSAFE release,
  platform, and roadmap control.
  **Why it still loses:** upstream already publishes the required components-disabled binary. A fork
  adds Go maintenance, security-fix tracking, spec-drift work, and trademark obligations without
  filling a current capability gap.
- **Best case for F:** Prowler already provides Enterprise jobs, tenancy, persistence, ReportLab PDF
  generation, and downloads; broader compliance platforms may also manage evidence and audits.
  **Why it still loses:** none of the pressure-tested platforms supplies the required
  CycloneDX + OSCAL + PDF Evidence Pack contract. Prowler's report code is coupled to Django ORM, RLS,
  Celery, and Prowler compliance models. Use Prowler as the Enterprise host and borrow its ReportLab
  patterns, not its pack implementation.

The strongest case for `epack` is deliberately bounded: it owns generic acquisition and packaging,
while BreachSAFE owns authorization, evidence meaning, OSCAL policy, and report content. It currently
generates neither BreachSAFE OSCAL nor PDF and cannot enforce cross-artifact meaning by itself.

## TAO versus full `epack`

The inspected TAO baseline is an accepted design and contract set, not a mature runtime to migrate.
Full `epack` is authoritative for this capability. “Port TAO” does not mean copying its schemas into
the pack; it means retaining only useful product invariants outside `epack`, and only when a concrete
feature needs them.

Scores are 1–5. Contract fit, authorization safety, and reuse/minimal owned code are ×3; effort/TCO,
portability, upstream leverage, and two-consumer replaceability are ×2. Maximum is 85.

| Option | Fit ×3 | Auth ×3 | Reuse ×3 | Effort ×2 | Portable ×2 | Upstream ×2 | Replaceable ×2 | Total |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| **A — Implement full TAO design; use only `epack-core`** | 5 | 5 | 2 | 1 | 4 | 2 | 5 | **60/85** |
| **B — Authoritative full `epack` + optional external product controls only when required** | 5 | 4 | 5 | 5 | 4 | 5 | 5 | **80/85** |
| **C — Unmodified `epack` with no product authorization/interpretation guards** | 4 | 2 | 5 | 5 | 4 | 5 | 4 | **69/85** |
| **D — Put the missing semantics in Prowler** | 2 | 3 | 2 | 3 | 1 | 5 | 1 | **41/85** |

**Selected architecture: B.** The retain/retire map is:

| TAO design area | What full `epack` already owns | BreachSAFE action |
|---|---|---|
| `AssessmentProfile`, `CapabilityManifest` | project config, component protocols/SDK, catalog, lock/sync | Do not implement a second registry. Publish QuReddy and future collectors as pinned `epack` components plus small BreachSAFE project presets. |
| `ResolutionLock` component/binary inventory | `epack.lock`, per-platform digests, signer identity, frozen verification | Do not port. External authorization may reference the lock digest if a service later needs that binding. |
| execution plan/request, provider dispatch, parallel scheduler, collection limits | frozen collect, verified copy-before-execute, restricted environment, time/output/artifact limits | Do not port. Supply authorized values through an ephemeral `epack` project and invoke upstream directly on an isolated runner. |
| raw artifact index, ZIP/fixity, signing, merge, remote delivery | standard manifest/artifacts, verify/sign, provenance-preserving merge, push/pull | Do not port. Use upstream artifacts and receipts directly. |
| `Mission` | `epack.yaml` already selects components/config; CBOM carries actual target/run facts | Do not port in M0. Reuse only the bounded-intent concept for a future public execution API; keep it outside the pack. |
| `AuthorizationDecision` / `ExecutionGrant` | no tenant/scope authorization plane | Add only for remote or multi-tenant execution, as an external fail-closed runtime gate. Never make it a default pack artifact. |
| receipt states and coverage | collector/tool results cover execution; real CBOM carries completed scan status, attempts, target, and timing | Use existing facts. `epack collect` currently emits no pack when a collector fails; keep failure/cancellation in the initiating job until portable failed-run evidence becomes a demonstrated requirement. |
| `TAOEvidenceEnvelope` / `TAOEvidencePack` | standard manifest, source metadata, artifact schemas, provenance, attestations | Do not port. `epack` is the sole pack authority; no `AssessmentRecord` or second semantic manifest by default. |
| `InterpretationResult` and OSCAL boundary | no governed evidence-to-control interpretation | Retain in Qurum/ETC. Mint serializes/validates only after governed interpretation. |
| Prowler consumer boundary | no BreachSAFE projection contract | Retain exact-pack preservation, loss-aware projection, idempotency, and Prowler replaceability. |
| standalone API/run lifecycle | CLI and local background jobs, but no BreachSAFE multi-tenant service contract | Defer until a service is required. If built, keep tenant binding, idempotency, cancellation, and evidence retrieval outside both `epack` and `breachsafe-evidence`. |

There is therefore no TAO contract code to port into `breachsafe-evidence` in M0. BreachSAFE owns
only cross-artifact product policy, governed interpretation, PDF presentation, and the minimal
process call needed because the project is Python and the upstream API is Go/CLI. Future
authorization/service contracts need separate capability evidence and remain outside the portable
envelope.

## Pressure-test evidence

All tests ran in isolated `/tmp` directories. No test modified the repository.

### Real CBOM and Mint-OSCAL output

The input was the real `/Users/paul/Downloads/qureddy-cbom.json` artifact:

```text
size=38296
sha256=68c69ec987c435c159f79eba29dacb0284af1df754d498541f9ab8ab3ad8faba
```

It passed the official CycloneDX 1.7.1 schemas, QuReddy semantic validation, and CycloneDX CLI
0.33.1. Mint-OSCAL 0.1.13 was then run under Python 3.14.6:

```text
$ mint-oscal poam generate --from cbom --extension breachsafe --validate \
    /Users/paul/Downloads/qureddy-cbom.json
exit=0
output=/tmp/breachsafe-real-cbom-oscal.jyyoBX/qureddy-poam.oscal.json
size=3719
sha256=af95138470e6918cc7df7246125895c24eab8e0e60e8bdd6df6e5ed16121d557
```

The resulting OSCAL 1.1.2 POA&M also passed the independently pinned `oscal-cli` validator. It
contained one observation, one risk, and one POA&M item. That exposes a product gap rather than
hiding it: the real CBOM has six native QuReddy findings, while the current generic Mint-OSCAL CBOM
adapter emits one aggregate item. One-to-one or explicitly justified aggregate traceability is a
gate before calling the output auditor-grade.

### Reduced upstream binary and proposed folder layout

The v0.3.0 Darwin arm64 release asset was downloaded and matched its published digest:

```text
$ shasum -a 256 epack-core-darwin-arm64
6d3456d0052cd944a40a47dc2d400ba720bdd4b7c15ebb97c9d55b46ad5c3903

$ epack-core-darwin-arm64 version --json
{"version":"0.3.0","components_enabled":false,...}
```

The reduced binary then built and verified the exact CBOM and OSCAL bytes in nested run folders:

```text
$ epack-core build qureddy-scan-f9e12e306ca2.epack \
    --stream breachsafe/qureddy/scan-f9e12e306ca2 \
    --source qureddy:0.2.29 \
    --source breachsafe-mint-oscal:0.1.13 \
    --file qureddy-cbom.json:artifacts/runs/f9e12e306ca2/evidence/qureddy-cbom.cdx.json \
    --file qureddy-poam.oscal.json:artifacts/runs/f9e12e306ca2/assurance/qureddy-poam.oscal.json

$ epack-core verify --json --integrity-only qureddy-scan-f9e12e306ca2.epack
{"artifact_count":2,"attestation_count":0,
 "pack_digest":"sha256:299e0e41b9d8b997d74fca778aa9f315573d2dd929918a5faef265da64da0833",
 "verified":true}
```

The archive contained only `manifest.json`, `artifacts/`, and the two nested artifacts. Earlier
adversarial tests also confirmed that the upstream verifier rejects modified artifacts, rogue
top-level entries, traversal paths, and Windows-device paths; extraction preserved exact bytes.
Unsigned integrity verification passed, while verification with `--require-attestation` failed as
expected.

Important limit: the unsigned `pack_digest` binds artifact paths and digests, not every descriptive
manifest field. `stream`, `generated_at`, and `sources` remain self-asserted until an attestation signs
the manifest digest.

### Full `epack` stage-pack merge

Homebrew `epack` 0.3.0 reported commit
`878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8` and `components_enabled=true`. An isolated architecture
probe built an acquisition pack containing the real CBOM and a separate assessment-stage pack, then
merged them:

```text
acquisition pack digest = sha256:316fcfc6aa9026bfe49aff433ad9980ca8cdec4d63804c272e0763ec03bb10ec
assessment pack digest  = sha256:935af35b27d42392bc43bca2a83525dbab3a0651aba858c50f9640f55d800ede
release pack digest     = sha256:2ff626c2eae2c582d2e613f0854d48fc340f8b77a99e902294aec3f43bc8c71c
release verified        = true
```

The merge emitted two ordinary artifact entries—not nested `.epack` files—under paths prefixed by
the source streams. The CBOM retained its exact original digest. Standard manifest `provenance`
recorded each source stream, pack digest, manifest digest, and artifact count. This proves a clean
acquisition-plus-derived release topology; it does not yet prove collector authorization, component
isolation, cancellation, or portable failed-run behavior.

### Conformance status

The current upstream pair cannot yet support an Accepted ADR claim:

- Level 1 hardlink behavior conflicts between `CONFORMANCE.md`, `spec/v1/pack.md`, `rules.md`, and
  `test-vectors/zip-safety/special-files.json`.
- The Level 2 attestation predicate is `.dev` in `CONFORMANCE.md` but `.org` in the spec and vectors.
- The maximum path-segment length is 80 in the spec/vectors but 64 in traceability metadata; the
  traceability file declares 46 vector files while the snapshot contains 60 JSON vector files.
- `epack` v0.3.0's normal conformance run cannot find the separately checked-out vector repository and
  skips 41 top-level tests while reporting PASS. With vectors made visible, selected Level 1 tests
  report pass, but some cases only log expected behavior rather than exercise it; the full run has
  Level 2/provenance failures.

Therefore `epack` 0.3.0 has **not** demonstrated a clean full pinned-vector run. The exact evidence and
compatibility policy are recorded in
[`docs/compatibility/evidence-pack-v1.md`](../compatibility/evidence-pack-v1.md).

## Consequences

- Full `epack` is the selected acquisition/package implementation. Release admission remains blocked
  until #6, #10, and #11 close. Use the official components-disabled `epack-core` release in OSS/UX
  deployments that only build/verify/extract; admit full component execution only on explicitly
  isolated runners.
- Deployments pin version, commit, and per-platform binary digest. The invocation layer fails clearly
  if the binary is absent, unsupported, reports the wrong build, or exposes unexpected component capability.
  Retain upstream Apache-2.0 license and notices when redistributing either binary.
- The Python 3.14 package owns no pack contracts or pack lifecycle. Its integration code only invokes
  pinned upstream commands safely and relays their results. It does not duplicate manifest, hashing,
  path validation, ZIP, atomic writing, verification, extraction, merge, signing, lock, component,
  registry, or remote behavior.
- There is no `EpackEngine`, `EvidenceWorkspace`, `WorkspaceBuilder`, custom pack façade, or persistent
  staging tree in the public API. Generated OSCAL/PDF may use private temporary producer files before
  those files are handed to `epack`.
- The abandoned BagIt dependency, `_bagit.py`, custom semantic-manifest design, and related pack code
  were removed when the local work was rebaselined onto the epack-only branch. They are not an
  implementation fallback and must not return.
- ReportLab remains the direct optional PDF dependency under issue #5. The renderer consumes a frozen,
  typed report model and does not perform collection, control mapping, or pack sealing.
- The acquisition pack is immutable before interpretation. The assessment pack adds governed OSCAL
  and PDF, then standard merge produces the release. The same PDF bytes may be downloaded alone by
  OSS/UX or merged unchanged; there is no standalone generated HTML artifact in the first scope.
- The first version adds no custom manifest key, profile, overlay, semantic index, assessment record,
  TAO artifact, pack wrapper, or alternative pack lifecycle. Any extension must pass the separate
  capability-gap admission policy above.
- An unsigned pack proves structural integrity only. Enterprise authenticity later requires a
  Sigstore attestation plus exact issuer/subject policy and a pinned trust root.
- Evidence Pack v1 and `epack` 0.3.0 are pre-stable, the upstream ecosystem is young, and official
  release binaries currently cover Darwin/Linux amd64/arm64 rather than Windows. Compatibility tests
  and an explicit replacement seam are required.
- The normative specification and vectors are pinned independently from the non-normative engine.
  Updating either pin requires a reviewed compatibility run and recorded result; neither follows an
  upstream moving branch in CI or at runtime.
- Revisit this decision if a required platform lacks a safe binary, upstream cannot meet conformance
  or security requirements, the draft format changes incompatibly, or maintenance stalls. Stop and
  make a new build-versus-buy ADR; do not introduce a silent Python implementation, BagIt fallback,
  or permanent Go fork.
