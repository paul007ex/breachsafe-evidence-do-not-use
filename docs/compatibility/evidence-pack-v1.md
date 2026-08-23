<!-- SPDX-License-Identifier: Apache-2.0 -->
# Evidence Pack v1 compatibility record

- **Observed:** 2026-08-22
- **Normative candidate:** `locktivity/evidence-pack`
  `9b44a84b5fbf23103e0240e148f5678667aa2613`
- **Engine:** `locktivity/epack` 0.3.0,
  `878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8`
- **Decision:** no public conformance claim; ADR 0001 remains Proposed

## Authority

The normative candidate is the byte-for-byte `spec/v1/` tree plus applicable `test-vectors/` in
[`locktivity/evidence-pack`](https://github.com/locktivity/evidence-pack/tree/9b44a84b5fbf23103e0240e148f5678667aa2613).
Its [`GOVERNANCE.md`](https://github.com/locktivity/evidence-pack/blob/9b44a84b5fbf23103e0240e148f5678667aa2613/GOVERNANCE.md)
makes implementations and tooling non-normative. At inspection time the repository had no release or
tag, the specification identified itself as Version 1.0, Status Draft, and the vector set reported
Version 1.0.

`epack` is evaluated as one replaceable implementation. Passing an `epack` command is interoperability
evidence, not proof that the implementation conforms to every pinned normative rule.

## Normative conflicts

### Level 1 hardlinks

Three authorities disagree:

- [`CONFORMANCE.md` lines 14–23](https://github.com/locktivity/evidence-pack/blob/9b44a84b5fbf23103e0240e148f5678667aa2613/CONFORMANCE.md#L14-L23)
  requires Level 1 consumers to reject link entries including hardlinks.
- [`spec/v1/pack.md` lines 967–979](https://github.com/locktivity/evidence-pack/blob/9b44a84b5fbf23103e0240e148f5678667aa2613/spec/v1/pack.md#L967-L979)
  says hardlinks are not reliably represented in ZIP, implementations must not detect them through
  metadata, and all file entries must extract as regular files.
- [`spec/v1/rules.md` R-326/R-327](https://github.com/locktivity/evidence-pack/blob/9b44a84b5fbf23103e0240e148f5678667aa2613/spec/v1/rules.md#L209-L215)
  repeats the “do not detect; extract as regular” rule, while
  [`special-files.json`](https://github.com/locktivity/evidence-pack/blob/9b44a84b5fbf23103e0240e148f5678667aa2613/test-vectors/zip-safety/special-files.json#L12-L17)
  expects a hardlink rejection.

There is no honest Level 1 claim until upstream supplies one consistent expected behavior.
BreachSAFE will not implement a competing detector or extractor to paper over the conflict; the
pinned `epack` behavior is used as-is and the conflict remains a conformance blocker.

### Level 2 predicate

[`CONFORMANCE.md` line 32](https://github.com/locktivity/evidence-pack/blob/9b44a84b5fbf23103e0240e148f5678667aa2613/CONFORMANCE.md#L25-L35)
requires `https://evidencepack.dev/attestation/v1`; the attestation specification and vectors use
`https://evidencepack.org/attestation/v1`. No Level 2 claim is allowed until the authority agrees.

### Path length and vector traceability

The pack specification and `path-validation/length-limits.json` allow 80 UTF-8 bytes per path
segment. `test-vectors/traceability.yaml` describes the same limit as 64 bytes. The traceability file
also declares 46 total test files while the pinned vector tree contains 60 JSON files.

Until corrected, BreachSAFE delegates generated-path acceptance to the pinned `epack` implementation
instead of adding a second path validator. The test gate records which limit upstream enforces and
discovers vector files from the pinned filesystem rather than trusting the stale declared count.

## `epack` v0.3.0 harness gap

[`internal/conformance/runner.go`](https://github.com/locktivity/epack/blob/878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8/internal/conformance/runner.go)
looks for `../evidence-pack/test-vectors` relative to the `epack` module. The
[`epack` CI workflow](https://github.com/locktivity/epack/blob/878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8/.github/workflows/ci.yaml)
checks out only `epack`, so its ordinary `go test` run cannot see the separate normative repository.
The observed run skipped 41 top-level conformance tests and still reported PASS.

When the pinned vector tree was manually placed where the runner expects it, selected Level 1 tests
reported pass. That is not a complete proof: for example,
[`TestZipSafetySpecialFiles`](https://github.com/locktivity/epack/blob/878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8/internal/conformance/zip_safety_test.go)
logs expected behavior without constructing an archive or invoking the pack verifier for those cases.
The full visible-vector suite also had Level 2/provenance failures.

Exact conclusion: `epack` 0.3.0 has **not demonstrated a clean full pinned-vector run**. Selected
Level 1 cases report pass when vectors are visible, but the harness contains non-executing cases and
the normative Level 1 hardlink rule is internally contradictory.

## Interoperability evidence

These isolated `/tmp` probes succeeded:

- `epack-core` 0.3.0 built and verified a pack containing the exact real QuReddy CBOM and actual
  Mint-OSCAL output in nested artifact paths.
- Mutation, rogue-top-level-entry, traversal-path, and Windows-device-path probes were rejected;
  extraction preserved exact bytes.
- Full `epack` 0.3.0 built separate acquisition and assessment-stage packs and merged them into one
  release. The real CBOM retained digest
  `sha256:68c69ec987c435c159f79eba29dacb0284af1df754d498541f9ab8ab3ad8faba`.
- The merged manifest used the specification's standard `provenance` object, recorded both source
  pack and manifest digests, prefixed artifact paths by unique source stream, contained no nested
  `.epack` files, and passed `epack verify --integrity-only`.

These probes demonstrate the desired shape and exact-byte behavior. They do not prove full
conformance, component isolation, authorization, cancellation, or authenticity of an unsigned pack.

## Admission gates

Before ADR 0001 can become Accepted:

1. pin the complete approved normative snapshot and deterministic per-file hashes;
2. resolve or record an upstream disposition for every conflict above;
3. run every applicable Level 1 vector dynamically against the exact redistributed binary;
4. forbid test skips, missing fixtures, and log-only cases from counting as passes;
5. cross-build with one independent implementation when one is available;
6. pressure-test frozen full-component execution and any required external authorization boundary on
   an isolated runner without adding pack fields or artifacts;
7. demonstrate the real acquisition → interpretation/report → standard merge path;
8. record binary version, commit, platform, digest, vector commit, result, and deviations.

No documentation or release may say “Evidence Pack v1 conformant” until those gates pass.
