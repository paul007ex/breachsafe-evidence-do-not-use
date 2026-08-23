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
| `assemble-container-context.sh` | Fail-closed Linux context assembly from a checksummed coordinator release and already-qualified official core assets |
| `container/Dockerfile` | Copy-only scratch OCI runtime with two root-owned binaries, attributed licenses, and one private output volume seed |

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

## Unpublished scratch image rehearsal

The selected supported-runtime shape is a scratch OCI image. It is intentionally assembled from
prebuilt and prequalified bytes: the Dockerfile has no build stage, base distribution, shell,
package manager, network fetch, or runtime downloader. The target-specific context contains exactly
the coordinator, `epack-core`, BreachSAFE and ePack license/notice files, and an empty output seed.

Assembly rechecks the coordinator release checksum and embedded build identity. It also rechecks the
locked core executable, official checksum list, SLSA sidecar, and ePack attribution bytes after the
stronger `verify-epack-core-assets.sh` qualification and before copying anything. Run it from the
clean source checkout named by `BUILD_COMMIT`; it rejects a different HEAD or tracked-file drift:

```bash
BUILD_VERSION=0.0.0-dev
BUILD_COMMIT="$(git rev-parse --verify HEAD)"
BUILD_VERSION="$BUILD_VERSION" BUILD_COMMIT="$BUILD_COMMIT" \
  ./build/release-dry-run.sh /absolute/path/to/dist

SLSA_VERIFIER=/absolute/path/to/slsa-verifier \
  ./build/verify-epack-core-assets.sh /absolute/path/to/core-assets linux amd64

./build/assemble-container-context.sh \
  amd64 \
  /absolute/path/to/dist \
  /absolute/path/to/core-assets \
  "$BUILD_VERSION" \
  "$BUILD_COMMIT" \
  /absolute/path/to/new-container-context
```

The GitHub `workflow_dispatch` rehearsal builds the context twice as no-cache OCI archives. It uses
the source commit time as `SOURCE_DATE_EPOCH`, asks BuildKit to rewrite layer timestamps, requires
byte-identical outputs, inspects the closed image configuration and exact copied core, runs both
native version contracts under the hardened policy, proves that `/bin/sh` is absent, and generates
an image SBOM. OCI export uses Buildx v0.36.1 through pinned setup action v4.3.0 and BuildKit v0.32.2
at multi-platform digest
`sha256:28a898719c18a33f4e8000685287fa36fd0dd9560c6440227d3a732d79bb41d8` with the builder
container network disabled. CI inspects the exact OCI layers directly, then independently loads the
same Dockerfile, context, and build arguments for runtime checks because Docker Engine OCI import is
not portable across runners. The job neither uploads nor pushes the image.

The image contract is:

```text
/opt/breachsafe/bin/breachsafe-evidence  root:root 0555
/opt/breachsafe/bin/epack-core           root:root 0555
/licenses/breachsafe/{LICENSE,NOTICE}    root:root 0444
/licenses/epack/{LICENSE,NOTICE}         root:root 0444
/output                                  65532:65532 0700, empty volume seed
USER                                     65532:65532
ENTRYPOINT                               /opt/breachsafe/bin/breachsafe-evidence
CMD                                      seal
```

An authorized launcher must use a read-only root filesystem, read-only `/inputs`, only `/output`
writable, numeric nonroot execution, no network, all capabilities dropped, `no-new-privileges`, and
bounded CPU, memory, and PIDs. It must not mount over `/opt/breachsafe/bin` or expose a container
socket. A new named Docker volume inherits the private output seed; a bind/PVC destination must
already be owned by 65532:65532 without group/world write bits.

This is currently an **unpublished assembly proof, not a release artifact**. Issue
[#31](https://github.com/paul007ex/breachsafe-evidence/issues/31) blocks release on known findings
in the official v0.3.0 binary. Issue
[#32](https://github.com/paul007ex/breachsafe-evidence/issues/32) blocks redistribution until the
compiled dependency attribution set is complete and reviewed. A green image-shape rehearsal does
not waive either blocker.
