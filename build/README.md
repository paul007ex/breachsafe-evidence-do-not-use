<!-- SPDX-FileCopyrightText: BreachSAFE -->
<!-- SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0 -->
# Upstream release pins

This directory is the build-time trust boundary for the official ePack core and the Evidence Pack
Draft candidate. It contains no upstream implementation source or executable.

## Files

| File | Purpose |
| --- | --- |
| `epack-core.lock.json` | Four official components-disabled core artifacts, checksum list, SLSA sidecars, native version identity, and Apache license/notice bytes |
| `evidence-pack-spec.lock.json` | Exact Draft repository, normative tree, vector tree, observed outcomes, and claim limits |
| `evidence-pack-spec-files.sha256` | Complete 77-file allowlist for `LICENSE`, `NOTICE`, `spec/v1/`, and `test-vectors/` |
| `verify-epack-core-assets.sh` | Caller-supplied asset verification of release checksums, SLSA provenance, native identity, and attribution files |
| `verify-evidence-pack-snapshot.sh` | Exact commit, tree, allowlist, count, and file-digest verification |

The GitHub v0.3.0 release is not marked immutable. A tag or release URL is therefore insufficient.
An admitted binary must match its lock digest and official checksum entry, pass the pinned
`slsa-verifier` source-tag and subject checks, report the exact commit/version/platform with
components disabled, and arrive with the exact Apache `LICENSE` and `NOTICE` bytes.

Neither verification script fetches upstream artifacts. The pinned SLSA verifier may use its normal
trust-root and transparency services during this build-time qualification. A release build supplies
an asset directory from a controlled fetch and invokes the core verifier on a runner native to the
target:

```bash
SLSA_VERIFIER=/absolute/path/to/slsa-verifier \
  ./build/verify-epack-core-assets.sh /absolute/path/to/assets linux amd64

./build/verify-evidence-pack-snapshot.sh /absolute/path/to/evidence-pack-checkout
```

The core asset directory contains `checksums.txt`, the selected executable and its
`.intoto.jsonl`, plus `LICENSE` and `NOTICE` from the exact source commit. A runtime must never run
these fetch or qualification steps. Supported release assembly consumes only already-verified
bytes. Pin changes require a compatibility diff and issue #10 to rerun before release.
