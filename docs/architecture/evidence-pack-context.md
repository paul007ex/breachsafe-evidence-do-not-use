<!-- SPDX-License-Identifier: Apache-2.0 -->
# Evidence Pack context and source graph

- **Date:** 2026-08-22
- **State:** Proposed; real-artifact build/verify/merge pressure tests passed; conformance and
  execution-ownership gates remain open
- **Decision authority:** [ADR 0001](../decisions/0001-portable-evidence-pack-envelope.md)
- **Architecture epic:** [GitHub issue #1](https://github.com/paul007ex/breachsafe-evidence/issues/1)
- **TAO supersession tracker:** [BreachSAFE-TAO issue #29](https://github.com/paul007ex/BreachSAFE-TAO/issues/29)

## System context

```mermaid
flowchart LR
    spec["locktivity/evidence-pack<br/>normative spec + vectors<br/>external Apache-2.0"]
    epack["full epack<br/>components + frozen execution + packs<br/>external Apache-2.0"]
    corebin["epack-core<br/>components-disabled build/verify<br/>external Apache-2.0"]
    guard["optional Enterprise execution guard<br/>external to the pack"]
    core["breachsafe-evidence<br/>domain artifacts + PDF only<br/>Python 3.14"]
    ux["breachsafe-ux / Pro-Lite<br/>OSS export surface"]
    qurum["Qurum / ETC<br/>governed interpretation"]
    mint["Mint-OSCAL<br/>projection + validation"]
    prowler["Prowler / EnXemble<br/>jobs, auth, storage, download"]

    spec -->|"controls conformance"| epack
    spec -->|"controls conformance"| corebin
    spec -->|"pinned compatibility proof"| core
    prowler -->|"authenticated bounded request"| guard
    guard -->|"frozen project + lock"| epack
    qureddy["QuReddy epack component"] --> epack
    epack -->|"acquisition.epack + exact CBOM"| qurum
    qurum -->|"InterpretationResult"| mint
    qurum -->|"governed assurance facts"| core
    mint -->|"validated OSCAL"| core
    core -->|"OSCAL + PDF as ordinary inputs"| epack
    epack -->|"standard merge + final release.epack"| prowler
    core -->|"direct pinned CLI invocation"| corebin
    core -->|"exact CBOM + ReportLab PDF"| ux
```

The full `epack` runtime replaces TAO's planned component registry, lock/sync, dispatch, staging,
archive, signing, merge, and remote machinery if #11 passes. It is authoritative for pack and
component structures. Enterprise authorization remains external and is implemented only when a real
remote/multi-tenant feature requires it; no TAO contract becomes a default pack artifact.
Prowler is the initiating host and replaceable consumer, not the execution, evidence-meaning, or
portable-envelope authority. `breachsafe-evidence` does not import Mint-OSCAL; it accepts an already
projected and independently validated OSCAL artifact.

## Source-of-truth graph

```text
locktivity/evidence-pack @ reviewed commit
  ├── spec/v1/                         normative format/rules
  └── test-vectors/                    normative conformance behavior
             │
             ▼
third_party/evidence-pack/             pinned offline snapshot, never edited locally
             │
             ├──► compatibility/conformance tests
             └──► ADR and implementation constraints

locktivity/epack @ pinned release      sole pack-lifecycle implementation
  ├── full binary                      frozen component execution + pack lifecycle
  └── epack-core binary                reduced build/verify/extract/merge surface
             │
             ▼
direct pinned CLI invocation           no competing pack API or façade
             │
             ├──► immutable acquisition.epack
             ├──► immutable assessment.epack
             └──► signed merged release.epack

BreachSAFE-TAO ADR-0003                accepted current semantic/control authority
             │
             ▼
GitHub #11 + cross-repo superseding ADR
             │
             └──► retire TAO pack/runtime; retain only external product invariants when needed
```

An extracted directory is a disposable view of a verified pack. It is not another canonical object
and is never silently repacked as authoritative input. Stage packs are immutable source records;
standard merge provenance binds their pack and manifest digests into the final release lineage.

## Product flow

```text
optional external authorization
  └──► ephemeral epack project + pinned epack.lock
        └──► frozen QuReddy collector on isolated runner
              └──► acquisition.epack
                    ├──► exact CBOM ─► OSS/UX download
                    └──► Qurum/ETC InterpretationResult
                           ├──► Mint-OSCAL ─► validated OSCAL
                           └──► frozen ReportModel ─► ReportLab PDF
                                                   │
                                                   ▼
                                          assessment.epack
                                                   │
          acquisition.epack + assessment.epack ───┘
                              │
                              ▼
                     epack merge + verify + sign
                              │
                              ▼
                      final release.epack
                              │
                              ▼
                  Prowler preservation/projection
```

`epack collect` necessarily creates the acquisition stage pack. Post-collection interpretation,
OSCAL, and PDF become a second ordinary pack. The specification's merge operation produces a flat
release: source artifacts are stream-prefixed, exact bytes are retained, and source pack/manifest
digests are recorded in `provenance`. No nested archive or exploded-workspace authority is needed.

## Final release tree

```text
breachsafe-<run-id>.epack
├── manifest.json
├── artifacts/
│   ├── breachsafe/acquisition/
│   │   └── <safe-run-id>/
│   │       └── qureddy-cbom.cdx.json
│   └── breachsafe/assessment/
│       └── <safe-run-id>/
│           ├── qureddy-poam.oscal.json
│           └── quantum-readiness.pdf
└── attestations/                         # optional
    └── <8-char-identity-hash>.sigstore.json
```

This is base-spec-compatible: all payload files are manifest-indexed below `artifacts/`; merge
prefixes each non-merged source artifact with its unique stream; attestations are direct children
named `{identity-hash}.sigstore.json`. Product correlation uses ordinary upstream stream/artifact
inputs, and all path acceptance is delegated to the pinned `epack` implementation while the upstream
64-versus-80 conflict remains recorded as a conformance blocker. No TAO, assessment-record,
interpretation-index, or other BreachSAFE-specific artifact is present by default.

## Authority and extension rule

Evidence Pack v1 is the normative format authority and `epack` is the sole implementation authority
for everything it provides. BreachSAFE must not implement an alternate pack builder, manifest,
validator, path policy, digest, verifier, extractor, merger, signer, component protocol, lockfile,
registry, or remote. Before adding anything adjacent to that surface, an issue/ADR must prove a
concrete capability cannot be carried by existing `epack` behavior, CBOM, OSCAL, PDF, manifest
source/artifact metadata, component/tool result, profile/overlay, merge provenance, or attestation.
The capability is requested upstream first. Workflow-only tenant, authorization, idempotency,
cancellation, and job state stays outside the pack unless portable audit evidence for that exact fact
becomes a customer requirement.

M0 admits no BreachSAFE pack extension: only domain artifacts `epack` cannot generate—the CBOM,
governed OSCAL, and PDF—plus standard upstream structures and operations.

## Code context

```text
breachsafe-evidence/
└── src/breachsafe_evidence/
    ├── epack_cli.py
    │   └── minimal pinned process invocation; no pack model or lifecycle logic
    └── reporting/
        ├── model.py
        ├── renderer.py             ReportRenderer port
        ├── reportlab.py            ReportLab adapter/document assembly
        ├── theme.py
        └── components/
            ├── cover.py
            ├── executive_summary.py
            ├── scan_scope.py
            ├── findings.py
            ├── assurance.py
            ├── artifact_inventory.py
            ├── limitations.py
            └── footer.py
```

There is deliberately no `contracts.py`, `pack.py`, `EpackEngine`, `EvidenceWorkspace`,
`WorkspaceBuilder`, local Evidence Pack manifest/profile model, custom path validator, TAO contract,
second component registry, duplicate resolution lock, ZIP/digest/verification/extraction/merge/signing
implementation, registry, or remote. Optional Enterprise authorization/service code belongs outside
this package and is deferred until a concrete deployment requires it.

## Ownership and evidence state

| Capability | Authority | State on 2026-08-22 | Input | Output / proof |
|---|---|---|---|---|
| Evidence Pack format and conformance | `locktivity/evidence-pack` | **Pinned candidate; Draft; conflicts found** | Normative text and vectors | Commit `9b44a84...`; no conformance claim; compatibility record |
| Component execution, locks, pack lifecycle | full upstream `epack` | **Selected; release gate open** | Frozen project + authorized inputs | Real build/merge proof; isolation and authorization not proved |
| Reduced envelope operations | upstream `epack-core` | **Dynamically verified** | Real CBOM + real Mint-OSCAL output | Verified two-artifact `.epack`; components disabled |
| Remote/multi-tenant execution authorization | external Enterprise control | **Deferred capability** | Authenticated bounded request + policy | No pack artifact; add only when required and threat-modeled |
| Python process invocation | `breachsafe-evidence` | **Designed** | Literal pinned upstream command | No pack model; upstream JSON/exit status relayed losslessly |
| Shared PDF renderer | `breachsafe-evidence` | **Proposed** | Frozen report facts | Issue #5; no verified PDF yet |
| OSS downloads | `breachsafe-ux` | **Proposed integration** | CBOM and report result | CBOM/JSON/PDF, not an Enterprise pack |
| Governed evidence interpretation | Qurum/ETC | **Existing authority; integration proposed** | Acquisition pack / exact evidence | `InterpretationResult` with lineage and limitations |
| OSCAL serialization/validation | Mint-OSCAL after interpretation | **Generator verified; governed flow unproved** | `InterpretationResult` + assessment/control context | Schema-valid OSCAL; direct-CBOM six-to-one gap remains proof-only |
| Enterprise workflow and delivery | Prowler/EnXemble | **Proposed integration** | Bounded request plus final verified pack | Initiation, storage, retention, download, loss-aware projection |

## Upstream snapshot boundary

Vendor the full normative `spec/v1/` tree and all `test-vectors/`, not the complete upstream
repository and not the rendered website. Also preserve upstream `LICENSE`, `NOTICE`,
`GOVERNANCE.md`, `CONFORMANCE.md`, `CHANGELOG.md`, `SECURITY.md`, and `TRADEMARKS.md`, plus a
BreachSAFE-generated `UPSTREAM.json` containing:

- repository URL and exact commit;
- retrieval date;
- declared spec/vector versions and draft status;
- SHA-256 for every copied file;
- explicit allowlist and exclusions;
- upstream license identifier.

The initial reviewed candidate is commit
[`9b44a84b5fbf23103e0240e148f5678667aa2613`](https://github.com/locktivity/evidence-pack/commit/9b44a84b5fbf23103e0240e148f5678667aa2613).
Because the upstream repository has no tag or release today, the import issue must re-check the commit
at execution time and record why that exact revision was selected. Known spec/vector/engine
contradictions and the no-claim policy are in
[`docs/compatibility/evidence-pack-v1.md`](../compatibility/evidence-pack-v1.md).
