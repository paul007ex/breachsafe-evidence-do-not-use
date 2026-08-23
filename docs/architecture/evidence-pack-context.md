<!-- SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0 -->
# Evidence compiler context and package graph

- **Date:** 2026-08-23
- **State:** M0 `seal` implemented; unpublished scratch runtime selected; release blockers open
- **Decision authority:** [ADR 0002](../decisions/0002-use-pinned-epack-core-process-boundary.md)
- **Architecture tracker:** [GitHub issue #17](https://github.com/paul007ex/breachsafe-evidence/issues/17)
- **Navigation:** [Documentation index](../README.md)

## Contents

- [Boundary](#boundary)
- [Context and trust boundaries](#context-and-trust-boundaries)
- [Execution sequence](#execution-sequence)
- [Supported runtime image](#supported-runtime-image)
- [Standalone and Enterprise paths](#standalone-and-enterprise-paths)
- [Ownership](#ownership)
- [State machine](#state-machine)
- [Minimal source tree](#minimal-source-tree)
- [Standard pack tree](#standard-pack-tree)
- [Milestones](#milestones)
- [Claims and stop rules](#claims-and-stop-rules)

## Boundary

`breachsafe-evidence` is a Go artifact coordinator. M0 admits exact caller-supplied files, invokes a
pinned official `epack-core` executable to build and verify a standard pack, and atomically publishes
the result. M1 adds a Go human-report projection. This repository does not collect evidence, invoke
QuReddy or Mint, authorize users, operate tenants or jobs, store evidence, or define signing trust.

## Context and trust boundaries

```text
EXTERNAL PRODUCERS                    AUTHORIZED HOST

QuReddy -> exact CBOM -----------+
                                  |
Mint -> exact OSCAL --------------+--> auth | tenant | job | policy
                                  |              |
Go report -> exact PDF -----------+              | authorized request
                                                 v
                     . . . privilege boundary . . . . . . . . . . .
                                                 |
                                  +--------------v---------------+
                                  | BREACHSAFE-EVIDENCE          |
                                  |                              |
                                  | strict request transport     |
                                  | admit roles, bounds, hashes  |
                                  | record correlation claim     |
                                  +--------------+---------------+
                                                 |
                     . . organizational/process boundary . . . . .
                                                 |
                                  +--------------v---------------+
                                  | OFFICIAL EPACK CORE          |
                                  | pinned, components disabled  |
                                  | build -> verify              |
                                  +--------------+---------------+
                                                 |
                     . . . publication boundary . . . . . . . . .
                                                 |
                                  +--------------v---------------+
                                  | atomic no-clobber publish    |
                                  | .epack + path-free receipt   |
                                  +--------------+---------------+
                                                 |
                                                 v
                                     Enterprise evidence store

same exact PDF bytes --------------------------------> authorized PDF download
```

Data flows crossing the first boundary are untrusted until admitted. The core executable is
third-party code with a separate license and release provenance. The publication boundary moves
verified staging output into host-owned persistence. The final destination parent must be a real
directory without group/world write bits so another local user cannot swap the private attempt entry.
This does not defend against ancestor-path replacement or another process with the coordinator's
same UID and mutation authority. The authorized host must isolate that trust domain and keep the
parent ancestry and pinned executable path immutable for the attempt. It must not provide a Docker
socket or unbounded network/filesystem privileges to the coordinator.

The coordinator enforces input/output bytes, counts, diagnostic capture, deadlines, cleanup, and
publication semantics. The supported container or host launcher enforces CPU, memory, PID,
filesystem, capability, and network limits. A release claim must name the enforcing layer.

TAO is outside every boundary shown above. An independently selected workflow may use TAO before the
authorized request, but no TAO object, package, schema, or runtime enters this component or pack.

## Execution sequence

```text
STDIN JSON REQUEST
   |
   | <= 1 MiB; depth <= 32; reject invalid UTF-8, duplicate/wrong/unknown fields
   v
DECODED
   |
   | reject missing/duplicate roles, excessive bytes, unsafe names
   v
HASHED
   |
   | copy once into private staging while hashing; compare expected SHA-256
   v
ADMITTED
   |
   | ePack reads private copies through fixed argv + controlled env + deadline
   v
SEALED
   |
   | epack verify --integrity-only
   v
VERIFIED
   |
   | same-filesystem atomic no-clobber publication
   v
PUBLISHED
   |
   | exact-write deterministic path-free receipt outside the pack
   v
RECEIPT

any pre-publication failure -> classify -> remove staging output -> preserve destination -> FAILED
post-publication receipt failure -> preserve published pack -> recovery receipt on stderr -> exit 74
```

Only `PUBLISHED` is pack success. Every failure before publication compensates by removing the
private attempt directory. Publication is the commit point: failure to remove the now-empty
directory is a success warning, not a retry-shaped error after output is already visible. The
coordinator never reopens the caller paths after its bounded copy, so a source-path mutation cannot
change the bytes given to ePack. `epack inspect` and `epack diff` are information operations. Neither
is verification.
The initial product seam needs only version discovery, `build`, and `verify`. The command resolves
the core only as an exact sibling of the real running coordinator executable. The selected scratch
image makes that sibling directory root-owned and immutable under the supported launcher contract;
no request, option, environment value, relative path, or `PATH` lookup selects the core. Generic
host archives remain mutable convenience artifacts, not the security proof.

## Supported runtime image

```text
CONTENT-ADDRESSED READ-ONLY SCRATCH ROOTFS

/opt/breachsafe/bin/
  breachsafe-evidence   root:root 0555
  epack-core            root:root 0555

/licenses/
  breachsafe/           root:root 0755 -> files 0444
  epack/                root:root 0755 -> files 0444

/output                 65532:65532 0700 -> sole writable volume

OCI config
  user        65532:65532
  entrypoint  /opt/breachsafe/bin/breachsafe-evidence
  command     seal
  stop        SIGTERM
```

The authorized launcher supplies read-only `/inputs` and one writable `/output`; makes the rootfs
read-only; sets no network; drops all capabilities; enables `no-new-privileges`; bounds CPU, memory,
and PIDs; and exposes neither a Docker socket nor any mount over `/opt/breachsafe/bin`. These are
launcher controls, not Go receipt claims. Root/daemon authority remains inside the trusted host.

The output parent policy still applies. A new named volume inherits the image's numeric owner and
0700 mode. A bind mount or persistent volume must be prepared with the same owner and without
group/world write bits. A world-writable output mount fails closed rather than being repaired by a
root product process.

The copy-only Dockerfile consumes an exact target-specific context produced after core
checksum/SLSA/native qualification. It has no build stage, base distribution, shell, package
manager, network fetch, or image push. Dispatch CI builds two no-cache OCI archives with fixed
timestamps and requires byte equality, then inspects/runs one ephemerally and generates an SBOM.

The shape is not yet distributable. Issue #31 blocks on known vulnerabilities compiled into the
official v0.3.0 core; issue #32 blocks on complete dependency attribution. Neither a green image
shape job nor the runtime immutability proof waives those supply-chain gates.

## Standalone and Enterprise paths

```text
M1 STANDALONE REPORT

exact CycloneDX CBOM + optional governed Mint facts
  -> bounded report projection
  -> renderer-neutral ReportModel
  -> selected Go PDF renderer
  -> exact PDF bytes + SHA-256
  -> authorized product download

M2 ENTERPRISE PACK

exact CBOM + source-linked Mint POA&M + same exact PDF
  -> authorized host correlation/provenance
  -> M0 composition gate
  -> pinned epack-core build + verify
  -> atomic .epack + receipt
  -> Enterprise store, retrieve, verify, and re-hash
```

The same PDF byte sequence serves both paths. The current Mint POA&M does not identify its source
CBOM SHA-256. M2 remains blocked by
[mint-oscal #126](https://github.com/paul007ex/breachsafe-mint-oscal/issues/126) or a separately
accepted governed correlation attestation.

## Ownership

| Capability | Owner | State | Proof |
|---|---|---|---|
| Evidence Pack format | Pinned Evidence Pack Draft and vectors | External | Snapshot and vector ledger |
| Pack lifecycle mechanics | Official pinned ePack core | Selected | Real artifacts, official verify/extract, adversarial cases |
| Request/receipt transport | `internal/cli` | Implemented `seal` command | Exact-field, duplicate, byte/depth, correlation, cancellation, stream/exit, golden-output, and fuzz tests |
| Artifact roles and attempt lifecycle | `internal/compose` | Implemented and internally adapted | Descriptor-swap, stage failure, deadline, output limit, cleanup, and real-core tests |
| Child-process contract | `internal/epackcli` | Implemented and internally coordinated | Version, argv, env, cancellation, diagnostics, exit tests |
| Publication | `internal/publish` | Implemented and internally coordinated | Kernel collision, concurrency, cross-device, staging-policy, and hardened-container tests |
| Scratch image assembly | `build/` plus authorized launcher | Implemented as unpublished proof | Exact context, reproducible OCI, rootfs/config, mutation, and hardened real-artifact probes |
| Report semantics | `internal/report` | Planned M1 | Field provenance and state fixtures |
| PDF bytes | selected Go renderer | Candidate not accepted | Rendered images, text, metadata, Unicode, pagination |
| CBOM and producer JSON | QuReddy or another producer | Outside | Exact digest and producer provenance |
| OSCAL POA&M | Mint-OSCAL | Outside | Exact command, digest, semantic and independent validation |
| Authorization and storage | Authorized host | Outside | Product integration proof |
| Signing and trust | Enterprise policy plus official ePack | Planned M3 | Identity and negative trust matrix |
| TAO orchestration | TAO | Independent | No dependency or milestone edge |

ePack owns its manifest, archive, paths, digests, verification, extraction, merge, and signature
mechanics. BreachSAFE does not wrap those operations with a parallel domain model.

## State machine

The coordinator owns one release attempt. It does not own a public workspace or durable job.

```text
JSON -> DECODED -> RECEIVED -> HASHED -> ADMITTED -> SEALED -> VERIFIED -> PUBLISHED -> RECEIPT
          |          |          |          |          |          |
          +----------+----------+----------+----------+----------+--------------------> FAILED

PUBLISHED -> receipt delivery failure -> PUBLISHED + exit 74
```

The host may persist its own job state. A receipt reports this attempt and exact digests without
echoing host paths. It is not a second pack manifest and is not embedded in the pack in M0.

## Minimal source tree

M0 starts as one vertical slice:

```text
cmd/breachsafe-evidence/
  main.go
internal/cli/
  cli.go
  seal_command.go
  seal_contract.go
internal/compose/
  errors.go
  model.go
  open_unix.go
  open_unsupported.go
  seal.go
  service.go
internal/epackcli/
  epackcli.go
  errors.go
  output.go
  pins.go
internal/publish/
  errors.go
  publish.go
  rename_darwin.go
  rename_errors_unix.go
  rename_linux.go
  rename_unsupported.go
internal/version/
  version.go
build/
  assemble-container-context.sh
  container/Dockerfile
  container_contract_test.go
  epack-core.lock.json
testdata/evidence/
tests/
go.mod
go.sum
```

This is a dependency map, not a file quota. Issue #18 created only the foundation files exercised by
help, version, build, tests, or gates. Issues #3 and #8 own the strict transport adapter, coordinated
admission/build/verify/publication transaction and command wiring. Issue #10 owns the implemented
unpublished scratch-image proof plus remaining compatibility and conformance disposition.
`internal/report` and `internal/pdf` arrive only with M1 behavior. Do not create empty packages,
generic service/repository/controller layers, a workspace abstraction, or speculative interfaces.

Dependency direction:

```text
main -> cli -> compose -> epackcli
                 |
                 `------> publish

M1 only: cli -> report -> pdf -> exact PDF -> compose
```

## Standard pack tree

The observed v0.3.0 output needs no BreachSAFE extension:

```text
manifest.json
artifacts/
  breachsafe/
    acquisition/
      qureddy-cbom.cdx.json
    assessment/
      qureddy-poam.oscal.json
      quantum-readiness.pdf
attestations/                         optional; deferred beyond M0
```

No custom top-level directory, semantic index, workspace, profile, overlay, TAO object, tenant state,
or BreachSAFE manifest field is admitted. A machine receipt remains outside the standard pack. It
must distinguish the official semantic `pack_digest` from the exact outer `.epack` file SHA-256:
repeated official builds over unchanged artifacts have produced different archive bytes with the
same semantic digest. If a required capability cannot be expressed through the official core, raise
it upstream and apply ADR 0002's revisit rule.

## Milestones

```text
M0: seal exact existing artifacts
  #7 docs -> #18 Go foundation -> #6 pins -> #8 seam -> #3 hardening -> #10 proof
  release eligibility also requires #31 vulnerability and #32 attribution closure

M1: one honest standalone PDF
  #4 CBOM/report contract -> #5 renderer -> #19 authorized host handoff

M2: authorized Enterprise Evidence Pack
  M0 + M1 + Mint source-digest proof -> #16 store/retrieve/verify proof

M3: signing and trust
  #20 identity + custody + transparency/offline + negative trust proof
```

Milestone descriptions and exit evidence are maintained on GitHub. TAO is not an exit criterion.

## Claims and stop rules

- A verified unsigned pack demonstrates structural integrity, not authenticity.
- A signature demonstrates only the verification policy that actually passed.
- Pack integrity cannot establish collection authorization, completeness, semantic correctness,
  source derivation, control satisfaction, or compliance.
- Report facts remain observed, producer-asserted, governed, conflicting, or unknown. Presentation
  never upgrades their authority.
- Missing, failed, partial, unavailable, conflicting, and `UNKNOWN` states remain distinct.
- An upstream failure blocks the capability or claim. It never triggers a local pack implementation.
- A child-process failure, cancellation, verification failure, or output collision cannot publish.
- A PDF renderer that clips, omits, corrupts, or cannot meet an accepted archival/accessibility
  requirement is rejected even if it emits syntactically valid PDF bytes.
