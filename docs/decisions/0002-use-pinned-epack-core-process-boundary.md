<!-- SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0 -->
# 0002: Use a pinned epack-core process boundary

- **Date:** 2026-08-22
- **Status:** Accepted; implementation and compatibility gates remain open
- **Deciders:** BreachSAFE maintainers
- **Decision issue:** [#17](https://github.com/paul007ex/breachsafe-evidence/issues/17)
- **Supersedes:** [ADR 0001](0001-portable-evidence-pack-envelope.md)
- **Implementation issues:** #2, #3, #6, #7, #8, #10, #18
- **Navigation:** [Documentation index](../README.md)

## Contents

- [Context](#context)
- [Decision](#decision)
- [Architecture and ownership](#architecture-and-ownership)
- [Options and score](#options-and-score)
- [Steelman and kill shot](#steelman-and-kill-shot)
- [Pressure-test evidence](#pressure-test-evidence)
- [Security and correctness rules](#security-and-correctness-rules)
- [Consequences](#consequences)
- [Revisit when](#revisit-when)

## Context

ADR 0001 selected direct imports of ePack's public Go packages. That path compiled, built a real
pack, and interoperated with the official core executable. The same probe also selected a large
transitive dependency graph for a component whose only M0 need is standard pack build and verify.

The architecture must satisfy these constraints:

- one small Go 1.26 first-party implementation;
- exact caller-supplied CBOM, OSCAL, and PDF bytes;
- no custom manifest, ZIP, digest, extraction, merge, signing, or BagIt behavior;
- pinned and reviewable third-party bytes with independent interoperability proof;
- bounded input, child execution, diagnostics, cancellation, cleanup, and output publication;
- no collection, Mint invocation, TAO, tenancy, storage, or signing trust policy;
- a Go PDF renderer selected independently in M1; and
- PolyForm Noncommercial for first-party files, with Apache-2.0 preserved for ePack.

Unknown non-functional requirements remain explicit: production throughput, maximum supported pack
size, Windows distribution, streaming, PDF/A, PDF accessibility, and signing policy.

## Decision

Implement `breachsafe-evidence` as a small Go 1.26 coordinator that invokes the exact pinned,
official, components-disabled `epack-core` executable through a bounded process boundary.

M0 uses only the official core `build`, `verify`, and version discovery paths. A supported release
image contains the coordinator, the pinned core executable, and its Apache license and notices. The
coordinator does not download a binary at runtime or search an uncontrolled `PATH`.

Direct ePack public Go packages remain a fallback if a measured requirement cannot be met through
the CLI. The full ePack component platform is rejected for this component.

The implementation remains Go-only. The core executable is third-party Go software distributed as
a separate binary in the same release image. There is no Python runtime, FFI bridge, sidecar
service, copied ePack source, or second BreachSAFE implementation.

## Architecture and ownership

```text
authorized host
  auth | tenant | job | retention
          |
          | exact paths + expected digests + policy
          v
  BreachSAFE composition gate
  roles | type | bounds | digests | claim state
          |
          | fixed argv, controlled environment, caller context
          v
  pinned official epack-core
  build -> verify
          |
          v
  atomic no-clobber publish + deterministic receipt
          |
          v
  Enterprise evidence store

same exact Go PDF bytes -----------------> authorized standalone download
```

Ownership is strict:

| Capability | Owner |
|---|---|
| Evidence Pack normative behavior | Pinned Evidence Pack Draft and vectors |
| Pack manifest, layout, digest, ZIP, verification, extraction, merge, and signing mechanics | Official pinned ePack implementation |
| Artifact roles, bounds, expected digests, claim policy, process control, receipt, and atomic publication | `breachsafe-evidence` |
| CBOM and producer-native JSON | QuReddy or another admitted producer |
| OSCAL derivation and semantic checks | Mint-OSCAL |
| Human report model and Go PDF | `breachsafe-evidence`, beginning in M1 |
| Authorization, producers, tenants, jobs, storage, retention, entitlement, and signing trust | Authorized host |

ePack verifies bytes and envelope structure. It does not establish producer authenticity,
authorization, collection completeness, same-run derivation, governed meaning, control
satisfaction, or compliance.

## Options and score

Scores use 1 to 5 multiplied by the stated weight. The maximum is 85.

| Criterion | Weight | A: pinned core process | B: direct public Go packages | C: full component platform |
|---|---:|---:|---:|---:|
| Fit to requirement | 3 | 4 | 5 | 2 |
| Extensibility | 3 | 4 | 4 | 3 |
| License | 3 | 5 | 5 | 5 |
| Ownership and lock-in | 2 | 3 | 3 | 3 |
| MVP and ongoing cost | 2 | 5 | 2 | 2 |
| Coupling and portability | 2 | 4 | 3 | 3 |
| Upstream health | 2 | 2 | 2 | 2 |
| **Weighted total** |  | **67 / 85** | **62 / 85** | **50 / 85** |

Option A is selected.

## Steelman and kill shot

### A: Go coordinator plus official pinned core

Steelman: the official executable owns the security-sensitive pack mechanics, contains pre-1.0
change behind a narrow process contract, and passed the real artifact flow in the intended hardened
container. It minimizes first-party code and Go module coupling.

Kill shot: the boundary proves only envelope fixity. The composition gate must separately enforce
admitted roles, expected hashes, limits, and honest claim state. The current Mint POA&M does not
embed the source CBOM digest, so M2 same-run derivation remains blocked by
[mint-oscal #126](https://github.com/paul007ex/breachsafe-mint-oscal/issues/126).

### B: Go coordinator importing public ePack packages

Steelman: the API is typed, context-aware, in-process, and exposes manifest/error objects directly.
The real probe built, reopened, and verified the artifacts and cross-built with CGO disabled.

Kill shot: the recorded probe resolved 375 modules and 535 compiled packages, including broad
Sigstore, TUF, OpenAPI, gRPC, and telemetry dependencies. That supply-chain and upgrade coupling is
not justified only to remove a proven local child process.

### C: Adopt the full ePack component platform

Steelman: collectors, tools, catalog, project files, remotes, and SDK commands could provide a
larger evidence automation environment with less new orchestration code.

Kill shot: M0 needs artifact-in/pack-out behavior. The v0.3.0 pressure test found installed
component binaries without execute permission, invalid SDK scaffolds, a successful CLI exit for a
failed tool result, and unsandboxed component subprocesses. The larger runtime adds capabilities and
risks outside the requirement.

## Pressure-test evidence

All exploratory material remains under `/tmp/go-pressuretest/`; it is not product source.

Pinned baseline:

```text
ePack version       v0.3.0
ePack commit        878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8
ePack Go baseline   1.26.0
spec commit         9b44a84b5fbf23103e0240e148f5678667aa2613
Darwin arm64 core   6d3456d0052cd944a40a47dc2d400ba720bdd4b7c15ebb97c9d55b46ad5c3903
Linux arm64 core    d8c3d1b0083c658b912bd4bcd8a57f08393ede2d01db424e753fac049a5a37c5
```

Real artifacts:

| Artifact | Bytes | SHA-256 |
|---|---:|---|
| QuReddy CycloneDX 1.7 CBOM | 38,296 | `68c69ec987c435c159f79eba29dacb0284af1df754d498541f9ab8ab3ad8faba` |
| Mint-OSCAL 0.1.13 POA&M | 3,719 | `af95138470e6918cc7df7246125895c24eab8e0e60e8bdd6df6e5ed16121d557` |
| Go PDF probe | 82,122 | `6a8c2438b633d108bafc92b71e14f38ff749b17097e7477c9fcab4841eda4bda` |

The host and hardened-container builds produced semantic pack digest
`sha256:cd5a947c583834e023f5392756a406a5ef0b238604a211c5cdddf1a737c9ecbf`.
Official build, integrity verify, extract, byte comparison, repeat-build semantic digest, tamper
rejection, truncated-pack rejection, existing-output rejection, and required-attestation rejection
were exercised.

The container proof ran the official Linux arm64 core as a numeric non-root user with no network,
a read-only root filesystem, all capabilities dropped, `no-new-privileges`, bounded CPU, memory,
and PIDs, read-only inputs, and one writable output mount.

The conformance suite produced 353 passing subtests, four skips, and three failures only after the
pinned vectors were made visible. A normal run had reported green while skipping 41 top-level tests.
No general conformance claim is permitted.

## Security and correctness rules

- Invoke an absolute approved executable with `exec.CommandContext`; never use a shell.
- Control environment and working directory. Do not pass caller-controlled flags or destination
  paths into the fixed ePack artifact mapping.
- Bound request bytes, artifact count and sizes, names, diagnostic output, deadlines, process
  resources, and produced pack size before publication.
- Open each caller artifact once, copy it into a coordinator-owned private staging directory while
  enforcing the byte limit and computing SHA-256, and compare the expected digest. Pass only the
  private copy to ePack so a caller cannot mutate bytes between admission and build.
- Create a private staging directory on the destination filesystem, build inside it, run
  `verify --integrity-only`, then publish with an atomic no-replace primitive. Any failure removes
  staging output and preserves the destination.
- Treat `inspect` and `diff` as information commands. Neither substitutes for verification.
- Render the PDF once in M1 and reuse those exact bytes for download and pack input.
- Keep integrity, signature validity, trusted identity, authorization, meaning, completeness, and
  compliance as separate states.

Issue #3 pressure-tested and accepted the artifact-admission subset below on 2026-08-23:

| Admission property | Accepted M0 value |
| --- | ---: |
| Required artifact roles | exactly 3: CBOM, OSCAL, PDF |
| One source path | 4,096 UTF-8 bytes |
| One admitted artifact | 104,857,600 bytes (100 MiB) |
| Aggregate admitted artifacts | 314,572,800 bytes (300 MiB) |

The coordinator opens each absolute source once with final-symlink and special-file protections,
copies from that descriptor into a fixed 0600 private path, hashes while copying, and removes only
files created by the failed attempt. Actual 100 MiB and 100 MiB-plus-one probes, source-path
replacement, symlink, FIFO, collision, cancellation, and digest-mismatch cases passed before these
values entered product code. The request, diagnostic, deadline, process-resource, and produced-pack
limits remain unaccepted until their own issue #3 boundary tests land. The implementation must not
claim an unenforced value.

The admission primitive adds only `golang.org/x/sys/unix` v0.46.0, the same version selected by
the pinned ePack v0.3.0 graph. It supplies the Darwin/Linux no-follow, close-on-exec, nonblocking
open flags needed to reject a final symlink and a FIFO without a check/open race or indefinite open,
and to prevent a terminal device from becoming the process's controlling terminal.
The active graph is exactly two modules, the dependency checksum is locked in `go.sum`, its Go
Authors BSD license is redistribution-compatible, `go mod verify` passes, and `govulncheck` reports
no known reachable vulnerability.

Issue #3 separately pressure-tested and accepted the atomic-publication subset on 2026-08-23:

| Publication property | Accepted M0 value |
| --- | ---: |
| One staging or destination path | 4,096 UTF-8 bytes |
| Staging-directory exposure | no group or world mode bits |
| Staging-pack shape | non-empty regular file, exact mode 0600 |
| Existing destination | preserve every entry type; fail with collision |
| Cross-filesystem attempt | preserve staging; create no destination; fail with `EXDEV` |

Darwin uses `renameatx_np(..., RENAME_EXCL)` and Linux uses
`renameat2(..., RENAME_NOREPLACE)`. The already admitted `x/sys` module supplies both operations.
There is no absence precheck, `os.Rename`, copy, or hard-link fallback; every unsupported platform
fails with a stable code. Thirty-two concurrent contenders produced exactly one winner, and an
actual Linux `/tmp`-to-`/dev/shm` attempt failed closed across filesystems. The selected operation is
namespace-atomic. Crash-durability and file/directory sync policy remain explicit later hardening and
are not implied by namespace publication or the attempt transaction.

Issue #3 pressure-tested and accepted the attempt transaction on 2026-08-23:

| Attempt property | Accepted M0 value |
| --- | ---: |
| Destination parent | final non-symlink directory; no group/world write bits |
| Private attempt directory | random child of destination parent; exact mode 0700 |
| One official-core stdout or stderr stream | 65,536 bytes (64 KiB) |
| Complete attempt duration | 5 minutes; a shorter caller deadline wins |
| Verified staging pack | 536,870,912 bytes (512 MiB) |
| Post-commit cleanup result | success plus explicit empty-workspace warning; never a retry error |

The selected pattern is one transaction script with compensation before the native publication
commit point. A caller-supplied workspace/client was rejected because it fragments same-filesystem,
limit, and cleanup guarantees across hosts. A generic Builder/workflow registry was rejected because
one fixed transaction does not justify the workspace/plugin abstraction this ADR excludes.

The parent-mode rule prevents mutation by a different unprivileged UID; it is not a same-UID
sandbox. Ancestor-path replacement, a process with the coordinator's mutation authority, and a
mutable executable path remain authorized-host deployment assumptions pending the remaining
immutable-image/path-to-exec proof in issue #3.

The coordinator preflights request shape and producer metadata before filesystem or child work,
creates the private directory beside the destination, admits exact files, invokes official build and
integrity verification, opens and hashes the bounded verified output, removes everything except that
output, and atomically publishes. Every pre-commit failure removes the attempt directory and leaves
the destination absent or unchanged. Publication is irreversible; inability to remove the now-empty
directory is returned as explicit result state rather than an error that invites an unsafe retry.

Two repeated Darwin builds and one Linux build over identical artifacts retained semantic digest
`sha256:cd5a947c583834e023f5392756a406a5ef0b238604a211c5cdddf1a737c9ecbf` and official
artifact equality but had three different outer-file SHA-256 values. The result and later receipt
must distinguish upstream `pack_digest` from exact `.epack` file SHA-256 and must not claim archive
byte reproducibility.

The internal coordinator now enforces artifact and pack bytes, counts, diagnostic capture, deadline,
cleanup, and publication semantics. The supported container or host launcher enforces CPU, memory,
PID, filesystem, capability, and network limits. Documentation and receipts must identify which
layer enforced each limit.

Issues #3 and #8 pressure-tested and accepted the transport adapter on 2026-08-23:

| Transport property | Accepted v1 value |
| --- | ---: |
| Encoded request | 1,048,576 bytes (1 MiB) |
| JSON container nesting | 32 |
| JSON field policy | exact required case-sensitive fields; no duplicate or unknown fields |
| Stream | fixed `breachsafe/evidence`; not caller-controlled |
| OSCAL-to-CBOM claim | exactly `not_claimed` or `caller_asserted`; never authenticated proof |
| Success output | deterministic path-free receipt with one newline |
| Failure output | stable code plus optional bounded/redacted core diagnostics; no raw cause text |

The selected shape is a CLI-owned transport DTO that maps immediately to the existing compose
transaction and maps its verified result into a presentation DTO. Putting JSON tags directly on
compose structs was rejected because it would freeze internal layout, expose deployment-only
configuration, and conflate correlation policy with the pack model. JSON Schema/code generation or
a CLI/RPC framework was rejected because one transport does not justify new dependencies or generic
command infrastructure, and those tools do not themselves provide a pre-decode byte gate or reject
duplicate keys.

That duplicate-key control is executable rather than assumed. Go's standard decoder with
`DisallowUnknownFields` accepted both a repeated `schema_version` (the last value won) and
wrong-case `SCHEMA_VERSION`. The adapter therefore bounds raw bytes first, validates UTF-8, walks
tokens for syntax/depth/decoded duplicate keys, checks exact raw object field sets, and only then
performs typed mapping through the existing compose/core/publication validators.

Receipt v1 records the two distinct pack digests, fixed-order verified input hashes, byte/count
state, explicit caller correlation claim, BreachSAFE build identity, actual pinned-core identity,
specification commit, and post-commit workspace-removal state. It remains outside the pack and
contains no timestamp or filesystem path. This intentionally supersedes this ADR's earlier
"output path" receipt wording: the authorized caller already knows the destination it requested,
while a persistable path exposes host topology without adding evidence.

This adapter is the first `internal/cli` path that imports the composition types, so release build
metadata and the binary SBOM now include the already locked `golang.org/x/sys v0.46.0` dependency.
That is an expected two-module release graph, not a new dependency introduced by this slice.

Issues #3 and #8 pressure-tested and accepted the executable command boundary on 2026-08-23:

| Command property | Accepted M0 value |
| --- | --- |
| User shape | exact `breachsafe-evidence seal`; no flags or positional values |
| Request transport | one schema-v1 JSON document on stdin |
| Core discovery | exact `epack-core` sibling of the real running coordinator executable |
| Complete command duration | five minutes across decode plus composition; shorter context wins |
| Cancellation | SIGINT/SIGTERM cancel; stable exit 130 before publication |
| Deadline | stable exit 124 before publication |
| Post-commit delivery failure | truthful published receipt replayed to stderr; exit 74 |

Sibling discovery was selected over a compiled global path because it preserves the same
two-binary layout across supported Darwin/Linux packaging and the later image. Environment and flag
configuration were rejected because the launching caller would choose executable code, violating
the issue's trust separation. The existing exact size/SHA-256/mode/native-identity checks still run
on every core operation. The remaining immutable-directory proof is not implied by discovery or
repeated hashing and stays open under issues #3 and #10.

Stdin was selected over a request-file path or artifact flags because it adds no second untrusted
open lifecycle and exposes no document in argv. Pressure testing rejected the intuitive
close-on-cancel design: closing `os.Stdin` from another goroutine did not unblock a terminal or
held-open pipe read on Darwin, and terminal read deadlines were unsupported. One bounded decode
worker selected against the command context exited blocked input with code 130 in 100/100 pipe
runs. It belongs only to this short-lived process; cancellation returns and immediate process exit
ends any blocked read worker.

The output contract also required executable proof. Go's direct `json.Encoder.Encode` returned nil
when a broken writer accepted only one byte. Responses are now fully encoded in memory and written
with an exact progress loop. A real closed stdout initially terminated the process with SIGPIPE 141
after the pack had committed. The entry point now ignores only SIGPIPE so the writer observes EPIPE,
replays the same complete `published` receipt on stderr, and exits 74. Writing success before commit
was rejected because it can lie; a durable receipt sidecar was rejected because two files cannot be
portably atomically committed and it expands the accepted M0 artifact lifecycle.

The real installed-shape probe placed the coordinator and exact official Darwin/arm64 core as
siblings, sealed the 38,296-byte QuReddy CBOM, 3,719-byte Mint POA&M, and 82,122-byte PDF, and
returned semantic digest
`sha256:cd5a947c583834e023f5392756a406a5ef0b238604a211c5cdddf1a737c9ecbf`. Official verify passed,
official extract reproduced all three exact input SHA-256 values, a second run preserved the first
pack with `publish_destination_exists`, SIGTERM during blocked stdin returned 130, and a real broken
stdout preserved the new pack while replaying its receipt on stderr with exit 74.

## Consequences

- The release contains two Go executables with separate ownership and licenses.
- First-party source remains small and does not import ePack's dependency graph.
- Release engineering must verify official binary provenance and include Apache license/notice
  material.
- The child-process boundary requires explicit argv, environment, cancellation, diagnostic, and
  resource-control tests.
- Direct public Go APIs remain available as an escalation path without becoming a second runtime.
- The full ePack component platform, BagIt, custom pack mechanics, Python, TAO, and signing remain
  outside M0.
- M1 adds report/PDF packages only after the renderer decision. M2 integrates the authorized host.
  M3 owns signing and trust policy.

## Revisit when

Reopen this decision when a required metadata field is unavailable through the core CLI, measured
process overhead prevents an accepted throughput target, Windows or in-process streaming becomes a
named requirement, a security defect remains unresolved in the core path, or upstream stops
publishing compatible verifiable binaries.

Escalation order is an upstream fix, a newer pinned release, a narrow public Go API adapter, then a
fork only as the final option.
