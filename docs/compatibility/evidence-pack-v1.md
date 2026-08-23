<!-- SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0 -->
# Evidence Pack v1 compatibility record

- **Observed through:** 2026-08-23
- **Normative candidate:** `locktivity/evidence-pack`
  `9b44a84b5fbf23103e0240e148f5678667aa2613`
- **Selected implementation:** official components-disabled `epack-core` v0.3.0,
  commit `878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8`
- **Fallback qualified:** ePack v0.3.0 public Go packages
- **Decision:** useful interoperability observed; no Level 1, Level 2, or general conformance claim
- **Navigation:** [Documentation index](../README.md)

## Contents

- [Authority](#authority)
- [Pinned runtime identity](#pinned-runtime-identity)
- [Selected command boundary](#selected-command-boundary)
- [Observed artifacts and pack](#observed-artifacts-and-pack)
- [Unpublished scratch image](#unpublished-scratch-image)
- [Command behavior](#command-behavior)
- [Direct Go API fallback](#direct-go-api-fallback)
- [Full component platform qualification](#full-component-platform-qualification)
- [Normative and conformance gaps](#normative-and-conformance-gaps)
- [Admission gates](#admission-gates)

## Authority

The byte-for-byte `spec/v1/` tree and applicable `test-vectors/` in the pinned
[`locktivity/evidence-pack`](https://github.com/locktivity/evidence-pack/tree/9b44a84b5fbf23103e0240e148f5678667aa2613)
commit are normative. Its governance document makes implementations and tooling non-normative. At
inspection time the repository had no release tag; the manifest schema called itself Version 1.0
and the project called the specification Draft.

The lock admits exactly 77 attributed files: `LICENSE`, `NOTICE`, eight normative `spec/v1/` files,
and all 67 files under `test-vectors/`, each by SHA-256. No specification prose, vector bytes, or
ePack implementation source is copied into this repository.

ePack is the selected implementation. A successful build or verify is interoperability evidence,
not proof that every pinned normative rule is satisfied.

## Pinned runtime identity

```text
project              github.com/locktivity/epack
version              v0.3.0
commit               878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8
upstream Go          1.26.0
license              Apache-2.0
components           disabled in epack-core
```

Official release core pins:

| Platform | Executable SHA-256 | SLSA bundle SHA-256 |
| --- | --- | --- |
| Darwin amd64 | `92f055bcdae446e01f383a2eaabc4e691997804573de27508fb3097bea560adf` | `07ebd88cfeba88aac1a274ff09c872bfc4035e0ad3f28c734926a0f9ef103ee1` |
| Darwin arm64 | `6d3456d0052cd944a40a47dc2d400ba720bdd4b7c15ebb97c9d55b46ad5c3903` | `0195aa099f1ad56089ce2561ff2ddc5cf163cb7abf1d5255cb9f4442773805f1` |
| Linux amd64 | `3fb1170974e730234d2b58fc5ad9041aca0afd2289ab8a5bb1cdae55bca8cfd1` | `9e5b52d407787000694473c9ad4b83205aae07fec1cf0dec4dd4284b058c7ef3` |
| Linux arm64 | `d8c3d1b0083c658b912bd4bcd8a57f08393ede2d01db424e753fac049a5a37c5` | `f9f3949b1bb22e0f38ac966a9c5b327dae758368964fea3ab2ef8175ee486e67` |

The official `checksums.txt` is 1,496 bytes with SHA-256
`6b8f321f3f3065b4b0302d23fd06628cc5f40d8245fae175f61f523fb248cf86`. GitHub reports the
release as not immutable, so its tag and URLs are locators rather than trust roots. Pinned
`slsa-verifier` v2.7.1 verified all four Sigstore bundles against source tag `v0.3.0`, commit
`878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8`, and the SLSA Go builder v2.1.0. Native version JSON
was exercised for Darwin arm64 and both Linux architectures; Darwin amd64 remains a native-runner
case for issue #10. Every exercised core reported Go 1.26.0, the expected source commit, and
`components_enabled: false`.

The upstream release publishes no SBOM or compiled-dependency attribution asset. A binary-mode
inventory observed 81 Go modules in the official core, while many license fields remained empty.
Identifying the admitted executable and including ePack's top-level Apache files is necessary but
does not prove complete dependency attribution. Issue
[#32](https://github.com/paul007ex/breachsafe-evidence/issues/32) blocks redistribution until that
set is complete and reviewed.

[`build/epack-core.lock.json`](../../build/epack-core.lock.json) and the
[Draft/vector lock](../../build/evidence-pack-spec.lock.json) are authoritative for supported build
inputs. Release assembly must verify their digests, provenance, native identity, and exact upstream
license/notice bytes before placement. Supported code cannot fetch an unverified binary at runtime.

## Selected command boundary

The M0 coordinator requires these commands:

```text
epack version
epack build <staging.epack> [fixed sources and fixed file mappings]
epack verify <staging.epack> --integrity-only
```

Independent tests also use:

```text
epack extract <published.epack> --all --output <empty-directory>
epack inspect <published.epack> --json
```

The tested build shape is:

```text
epack build output.epack \
  --stream breachsafe/qureddy-pressure-test \
  --source qureddy:local \
  --source mint-oscal:0.1.13 \
  --source breachsafe-report:probe \
  --file /inputs/qureddy-cbom.json:artifacts/breachsafe/acquisition/qureddy-cbom.cdx.json \
  --file /inputs/qureddy-poam.oscal.json:artifacts/breachsafe/assessment/qureddy-poam.oscal.json \
  --file /inputs/quantum-readiness.pdf:artifacts/breachsafe/assessment/quantum-readiness.pdf
```

The `--file` grammar is `source:destination`; the left side is a source path, not an artifact role.
There is no `epack pack` command in v0.3.0. The coordinator must construct fixed argv directly with
`os/exec`, never through a shell. Caller data cannot select flags or standard destination paths.

The issue #3 admission contract presents exactly one CBOM, one OSCAL, and one PDF to those fixed
paths in deterministic order. Each caller path is absolute, valid UTF-8, at most 4,096 bytes, opened
once without following its final symlink, and required to resolve to a non-empty regular file. The
coordinator streams at most 100 MiB per role and 300 MiB in aggregate into exclusive 0600 private
copies while checking the caller's lowercase SHA-256. These are BreachSAFE admission constraints;
they do not redefine the broader Draft or official-core artifact limits.

The issue #8 process seam freezes machine mode as `--json --ci --no-color`; build and verify also
use `--quiet`, and verification adds only `--integrity-only`. Version output must match the approved
platform digest, size, version, commit, Go version, build date, OS/architecture, and
`components_enabled: false`. Build accepts only the private fixed input names above and a fixed
staging output name. Its exact `{path, stream}` response is checked. The strict verification
response must report three verified artifacts, no attestations or error fields, the requested
stream, and a valid semantic pack digest. Unknown or trailing JSON is protocol drift and fails
closed. `inspect` remains independent acceptance evidence, not part of the product decision path.

## Observed artifacts and pack

The real QuReddy artifact had these properties:

```text
format       CycloneDX
specVersion  1.7
components   30
bytes        38,296
sha256       68c69ec987c435c159f79eba29dacb0284af1df754d498541f9ab8ab3ad8faba
```

Mint-OSCAL 0.1.13 at commit `1cfaed4758a561d849f1b07386b6fa5ab590e6d5` executed:

```text
mint-oscal poam generate --from cbom qureddy-cbom.json --extension breachsafe --validate
```

Its output was 3,719 bytes with SHA-256
`af95138470e6918cc7df7246125895c24eab8e0e60e8bdd6df6e5ed16121d557`. It declares OSCAL 1.1.2 and
contains one observation, one risk, and one POA&M item. Mint semantic checks passed. The exact output
was not validated by a separately installed NIST OSCAL CLI during this observation.

The Mint document contains producer and derived evidence but no source CBOM SHA-256. Pack integrity
therefore cannot prove that the POA&M came from the included CBOM. That gap is tracked in
[mint-oscal #126](https://github.com/paul007ex/breachsafe-mint-oscal/issues/126).

The temporary Go PDF probe was 82,122 bytes with SHA-256
`6a8c2438b633d108bafc92b71e14f38ff749b17097e7477c9fcab4841eda4bda`. It is a fixture for pack
behavior, not an accepted renderer output.

The host-built and container-built packs both produced semantic pack digest:

```text
sha256:cd5a947c583834e023f5392756a406a5ef0b238604a211c5cdddf1a737c9ecbf
```

Generated timestamps and manifest bytes differed between runs, while the semantic pack digest
remained stable. The internal coordinator repeated the build twice on Darwin and once on Linux. All
three outputs were 11,210 bytes and retained the semantic digest above, but their exact outer-file
SHA-256 values were respectively `c38dbc0f368d8fc85cf2c6165283cd0e61adf0042ea6454f61390c8d968ac13f`,
`df935ef77a1cb88d647282177297e60ac98067bc41634cd45823e45f18c93e53`, and
`d6f823c933c57b0145bbd79476fce25b7a0eadf2d32dab9dab93139120baee26`.
Official `diff` reported all three artifacts unchanged, and official extraction returned every
artifact byte sequence unchanged. The product result and later receipt must therefore record the
semantic digest and exact file SHA-256 separately; neither is a synonym for the other.

## Unpublished scratch image

Issue #10 selected a copy-only `scratch` OCI image over distroless-static and a generic host archive.
The target-specific build context is assembled only from a checksummed coordinator release, an
already-qualified official core, exact attribution files, and an empty output seed. The resulting
root filesystem contains four layers and this closed tree:

```text
/opt/breachsafe/bin/breachsafe-evidence  root:root 0555
/opt/breachsafe/bin/epack-core           root:root 0555
/licenses/breachsafe/{LICENSE,NOTICE}    root:root 0444
/licenses/epack/{LICENSE,NOTICE}         root:root 0444
/output                                  65532:65532 0700, empty
```

The OCI configuration fixes numeric user `65532:65532`, entrypoint
`/opt/breachsafe/bin/breachsafe-evidence`, command `seal`, stop signal `SIGTERM`, and only the
`/output` volume. There is no base distribution, shell, package manager, runtime fetch, or container
socket. Two no-cache OCI exports with fixed timestamps were byte-identical.

The exact real CBOM, Mint OSCAL, and PDF sealed in Linux arm64 and emulated Linux amd64 instances
with a read-only root filesystem and `/inputs`, no network, all capabilities dropped,
`no-new-privileges`, bounded PIDs/CPU/memory, and only `/output` writable. Independent Darwin
official verify and extraction preserved the semantic pack digest and all three input SHA-256
values. A pressure-only mutation probe could not truncate, chmod, rename, or create beside either
executable. A world-writable output bind failed preflight; an empty named volume initialized from
the private output seed passed.

This is an unpublished assembly and runtime proof, not release eligibility. Binary-mode
`govulncheck` v1.7.0 against the 2026-08-21 database reported 37 affected vulnerabilities in each
Darwin v0.3.0 core and 38 in each Linux core. Issue
[#31](https://github.com/paul007ex/breachsafe-evidence/issues/31) requires an official fixed release
and complete requalification. Issue #32 separately blocks incomplete dependency attribution. The CI
rehearsal must not upload or push an image, and a green image-shape result waives neither blocker.

## Command behavior

Observed v0.3.0 behavior relevant to M0:

- `build` refuses an existing output unless `--force` is supplied. M0 never supplies `--force`.
- `extract` refuses existing destination files unless `--force` is supplied.
- repeated builds preserve the semantic pack digest.
- a truncated archive exits with code 2.
- a valid ZIP with a tampered CBOM exits with code 1 and reports the digest mismatch.
- actual `extract` and `merge` reject an artifact digest mismatch.
- `inspect` does not verify first.
- `diff` can report unchanged for a tampered pack when the manifest is unchanged.
- `verify --require-attestation` rejects the unsigned M0 pack.

The process adapter must use exit status and a versioned machine contract. It must not classify by
human message text. Build success followed by verify failure is failure.

Signing is deferred. A pressure test created a no-transparency-log bundle with an ephemeral EC key,
but default verification rejected it because the verifier required a transparency-log threshold.
Issue #20 owns identity and trust policy. The ephemeral private key was deleted.

## Direct Go API fallback

An external module imported public `pack` and `pack/builder` packages, built and opened the real
artifacts, passed integrity verification, and produced output accepted by the official core. It
cross-built with `CGO_ENABLED=0`.

The recorded Go 1.26.5 probe resolved 375 modules and 535 compiled packages, including a broad
Sigstore, TUF, OpenAPI, gRPC, and telemetry closure. The public API is functional and typed, but its
dependency and pre-1.0 upgrade surface is not selected only to avoid a proven child process. ADR
0002 defines the conditions for reconsidering this fallback.

## Full component platform qualification

The official full v0.3.0 binary and every command family were exercised. The following defects were
reproduced:

- installed component binaries were written without execute permission;
- `sdk new collector` failed because a template function was undefined;
- generated tool, remote, and utility modules used an invalid ePack version requirement;
- `sdk test --verbose` placed the flag where conformance rejected it;
- a configured tool returned CLI exit 0 while its result document reported failure;
- tool outputs were sidecars and embedded mode was not implemented; and
- component processes ran unsandboxed with the invoking user's privileges.

These defects do not affect the selected core build/verify path. They reject adoption of the full
component platform for M0.

## Normative and conformance gaps

The pinned authorities disagree on:

- Level 1 hardlink rejection versus extraction as ordinary files;
- the Level 2 attestation predicate `.dev` versus `.org` domain;
- an 80-byte versus 64-byte path segment limit; and
- the declared versus present vector-file count.

An ordinary ePack conformance run without the vectors visible skipped 41 top-level tests and returned
green. With the pinned vectors visible, the observed result was:

```text
passing subtests   353
skips                4
failures             3
```

Three manifest-digest vector files lacked executed input, referenced access-policy coverage was not
implemented, and a special-file test logged expectations without invoking verification. No Level 1,
Level 2, or general conformance claim is allowed at this baseline.

## Admission gates

Before a release may claim compatibility with the pinned candidate:

1. pin the approved specification/vector snapshot and official platform binaries by exact digest;
2. verify binary version, commit, component-disabled state, release source, checksums, available
   provenance, and exact top-level license/notice bytes before image assembly;
3. assert applicable vector discovery and report pass, fail, skip, missing, and non-executing states;
4. round-trip the exact CBOM, governed OSCAL, and standalone PDF byte-for-byte;
5. pressure-test tamper, truncation, traversal, collision, special entries, limits, mutation,
   cancellation, diagnostic bounds, child cleanup, staging cleanup, and no-clobber publication;
6. assemble the closed scratch image reproducibly, inspect its bytes/configuration, and run the
   exact-artifact path under the supported hardened launcher contract;
7. prove the admitted official binary has no release-blocking vulnerability findings and supply a
   complete reviewed attribution set for every compiled dependency;
8. record every command, version, commit, platform, digest, exit status, vector count, and deviation;
   and
9. state the claim as measured interoperability and integrity only.

No documentation or release may say “Evidence Pack v1 conformant” while the blockers above remain.
