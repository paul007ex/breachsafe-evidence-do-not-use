<!-- SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0 -->
# Evidence Pack v1 compatibility record

- **Observed:** 2026-08-22
- **Normative candidate:** `locktivity/evidence-pack`
  `9b44a84b5fbf23103e0240e148f5678667aa2613`
- **Selected implementation:** `github.com/locktivity/epack` v0.3.0 public Go packages,
  commit `878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8`
- **Independent oracle:** official components-disabled `epack-core` v0.3.0
- **Decision:** interoperable baseline observed; no Level 1, Level 2, or general conformance claim
- **Navigation:** [Documentation index](../README.md)

## Contents

- [Authority](#authority)
- [Pinned module identity](#pinned-module-identity)
- [Public API boundary](#public-api-boundary)
- [Observed CBOM and Mint pipeline](#observed-cbom-and-mint-pipeline)
- [Normative conflicts](#normative-conflicts)
- [Executable conformance gap](#executable-conformance-gap)
- [Interoperability evidence](#interoperability-evidence)
- [Admission gates](#admission-gates)

## Authority

The byte-for-byte `spec/v1/` tree and applicable `test-vectors/` in the pinned
[`locktivity/evidence-pack`](https://github.com/locktivity/evidence-pack/tree/9b44a84b5fbf23103e0240e148f5678667aa2613)
commit are normative. Its
[`GOVERNANCE.md`](https://github.com/locktivity/evidence-pack/blob/9b44a84b5fbf23103e0240e148f5678667aa2613/GOVERNANCE.md)
makes implementations and tooling non-normative. At inspection time the repository had no release
tag; the schema called itself Version 1.0 and Status Draft.

epack is one selected, replaceable implementation. A successful epack call is interoperability
evidence, not proof that every pinned normative rule is satisfied.

## Pinned module identity

```text
module       github.com/locktivity/epack
version      v0.3.0
commit       878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8
go           1.26.0
sum          h1:Q6bpaLcTiVYpaf+en6pudtG9KSwnfHeM7H90TnRfCuc=
go.mod sum   h1:tX2qgeVUczsKmE6jGyauJ0VGXUZ8CHZBkrrWHj6KKOo=
license      Apache-2.0
```

Every implementation PR must resolve these facts again with `go list -m -json` and
`go mod download -json`, record `Dir`, `Sum`, `GoModSum`, `Origin.Hash`, `Replace`, workspace and
vendor state, and inspect the selected bytes. A moving branch or cached checkout is not proof.

The isolated direct-API probe used Go 1.26.5 and an explicit local replacement pointing to the
recorded epack commit. In that scope, `go list -m all` returned 375 modules and
`go list -deps .` returned 535 compiled packages. These are exact probe observations, not a future
release count. Issue #18 must repeat them without an unexpected replacement and treat any graph
change as review evidence.

## Public API boundary

| Required behavior | Selected public API | Rule |
|---|---|---|
| Build | `pack/builder.New`, artifact-add methods, `BuildContext` | Preserve caller bytes and use standard paths/metadata. |
| Open/read | `pack.Open`, `Manifest`, `ReadArtifact`, `SafeReader`, `Close` | No direct ZIP access. |
| Integrity | `Pack.VerifyIntegrity` and related pack methods | Reopen and verify before publish. |
| Attestation verification | `pack/verify` | Trust identity/policy is explicit and external. |
| Merge | `pack/merge.Merge`, safe merge options | Use standard provenance; no nested pack convention. |
| Sign | `sign.SignPackFile` and public signer interfaces | Admit only with a separate custody/trust requirement. |
| Failure classification | public `errors.Error`, `errors.Code`, `errors.CodeOf` | Preserve typed codes; never parse messages. |

Imports from `github.com/locktivity/epack/internal/...` are forbidden. An import guard must also
exclude component, collector, tool, dispatch, catalog, registry, remote, and CLI runtime packages.

The v0.3.0 builder documentation includes at least one example whose method arity does not match the
compiled API. Compile a tiny external consumer against every selected upgrade before accepting the
documentation as accurate.

## Observed CBOM and Mint pipeline

The first closed-loop source is the real QuReddy artifact `qureddy-cbom.json`, inspected from the
operator's local artifact directory. On 2026-08-22 it had these observed properties:

```text
format       CycloneDX
specVersion  1.7
components   30
bytes        38,296
sha256       68c69ec987c435c159f79eba29dacb0284af1df754d498541f9ab8ab3ad8faba
```

The CBOM declares `qureddy:scan.readiness=classically_weak` and carries per-component QuReddy
readiness assertions. Those are producer claims, not evidence-compiler findings. Mint independently
derived `classically_weak`; the BreachSAFE extension recorded `provenance=producer-confirmed` in the
POA&M. A future mismatch must remain visible rather than being resolved by the PDF layer.

Mint-OSCAL 0.1.13 at commit `1cfaed4758a561d849f1b07386b6fa5ab590e6d5` executed:

```text
mint-oscal poam generate --from cbom qureddy-cbom.json --extension breachsafe --validate
```

Its exact deterministic JSON output was 3,719 bytes with SHA-256
`af95138470e6918cc7df7246125895c24eab8e0e60e8bdd6df6e5ed16121d557`. The document declares
OSCAL 1.1.2 and contains one observation, one risk, and one POA&M item. Mint's in-process semantic
checks passed. No NIST `oscal-cli` executable was available in this observation, so this exact
artifact does not yet carry authoritative NIST schema-validation evidence. Mint's POA&M path and
`cbom` adapter are implemented; its Assessment Results and Component Definition emitters remain
planned/stubbed. The initial pack therefore promises an OSCAL POA&M only.

The current CBOM-parser candidate is the official
[`CycloneDX/cyclonedx-go`](https://github.com/CycloneDX/cyclonedx-go) v0.12.0 at commit
`717afd1da9a45403bfd0c44071b63fa95354498e`. The observed release is Apache-2.0, declares Go 1.25,
and includes CycloneDX 1.7 models and schemas, including cryptographic assets. This is candidate
evidence, not an accepted dependency. Issue #4 must prove bounded decode, schema validation,
unknown-field behavior, exact QuReddy field coverage, dependency/license posture, and honest
failure before admission. A successful generic JSON decode alone is insufficient.

## Normative conflicts

### Level 1 hardlinks

Three pinned authorities disagree:

- [`CONFORMANCE.md` lines 14 to 23](https://github.com/locktivity/evidence-pack/blob/9b44a84b5fbf23103e0240e148f5678667aa2613/CONFORMANCE.md#L14-L23)
  requires Level 1 consumers to reject link entries, including hardlinks.
- [`spec/v1/pack.md` lines 967 to 979](https://github.com/locktivity/evidence-pack/blob/9b44a84b5fbf23103e0240e148f5678667aa2613/spec/v1/pack.md#L967-L979)
  says hardlinks are not reliably represented in ZIP, must not be detected through metadata, and
  extract as regular files.
- [`spec/v1/rules.md` R-326/R-327](https://github.com/locktivity/evidence-pack/blob/9b44a84b5fbf23103e0240e148f5678667aa2613/spec/v1/rules.md#L209-L215)
  repeats the do-not-detect rule, while
  [`special-files.json`](https://github.com/locktivity/evidence-pack/blob/9b44a84b5fbf23103e0240e148f5678667aa2613/test-vectors/zip-safety/special-files.json#L12-L17)
  expects rejection.

No Level 1 claim is permitted until upstream supplies one consistent expected behavior.
BreachSAFE will not add another detector or extractor to paper over the conflict.

### Level 2 predicate

[`CONFORMANCE.md` line 32](https://github.com/locktivity/evidence-pack/blob/9b44a84b5fbf23103e0240e148f5678667aa2613/CONFORMANCE.md#L25-L35)
uses `https://evidencepack.dev/attestation/v1`; the attestation specification and vectors use
`https://evidencepack.org/attestation/v1`. No Level 2 claim is allowed until the authority agrees.

### Path length and vector traceability

The pack specification and `path-validation/length-limits.json` allow 80 UTF-8 bytes per segment;
`test-vectors/traceability.yaml` describes 64. The traceability file declares 46 vector files while
the pinned tree contains 60 JSON files.

The product delegates generated-path acceptance to the selected epack implementation and discovers
vectors from the pinned filesystem. It does not add a competing path validator or trust the stale
declared count.

## Executable conformance gap

The v0.3.0 conformance runner expects a sibling `../evidence-pack/test-vectors` tree. An ordinary
test run without it skipped 41 top-level cases and returned green. With the pinned vectors visible,
the observed result was:

```text
passing subtests   353
skips                4
failures             3
```

Observed failures:

- `TestAttestationValidBundle/payload_decodes`;
- `TestManifestProvenanceValidation/valid_Complete_merged_provenance`; and
- `TestManifestProvenanceValidation/valid_Merged_provenance_with_embedded_Sigstore`.

Three manifest-digest vector files lacked executed manifest input, referenced access-policy coverage
was not implemented, and `TestZipSafetySpecialFiles` logged expectations without building an archive
or invoking the verifier. A plain green package run is therefore not conformance evidence.

## Interoperability evidence

An isolated external Go module used `pack/builder`, reopened the output with `pack.Open`, and passed
`VerifyIntegrity` for a pack containing:

| Artifact | Size | SHA-256 |
|---|---:|---|
| Real QuReddy CycloneDX CBOM | 38,296 | `68c69ec987c435c159f79eba29dacb0284af1df754d498541f9ab8ab3ad8faba` |
| Actual Mint-OSCAL POA&M | 3,719 | `af95138470e6918cc7df7246125895c24eab8e0e60e8bdd6df6e5ed16121d557` |

The official v0.3.0 components-disabled core binary independently verified the generated pack.
Extraction preserved exact artifact bytes. The API probe cross-built with `CGO_ENABLED=0` for Linux
amd64 and Windows amd64. Mutation, rogue top-level entry, traversal, Windows-device path, and
required-attestation probes failed closed in the observed baseline.

These facts prove a useful direct-API integration seam and exact-byte interoperability. They do not
prove conformance, authenticity, authorization, semantic correctness, completeness, same-run
correlation, or compliance.

## Admission gates

Before a release may claim compatibility with a pinned Evidence Pack candidate:

1. pin the complete approved specification/vector snapshot with deterministic per-file hashes;
2. pin the exact epack module version, sums, source commit, Go version, and dependency graph;
3. compile and test an external consumer of every selected public API;
4. enforce import guards against internals and excluded runtime packages;
5. enumerate and execute every applicable vector; report pass, fail, skip, and non-executing
   separately;
6. round-trip the real CBOM, exact independently validated Mint POA&M, admitted producer JSON, and
   the exact standalone PDF byte-for-byte;
7. independently inspect generated output with the official core binary and, when available, a
   second implementation;
8. pressure-test traversal, collision, special entries, reserved paths, limits, source mutation,
   tampering, extraction, cancellation, temporary output, and atomic no-clobber publication; and
9. record version, commit, platform, digest, capability, vector commit, counts, results, and every
   deviation in machine-readable release evidence.

No documentation or release may say “Evidence Pack v1 conformant” while the blockers above remain.
