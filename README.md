<!-- SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0 -->
# BreachSAFE Evidence

BreachSAFE Evidence is a source-available BreachSAFE Enterprise Go module and CLI for turning an
exact, caller-supplied CycloneDX CBOM and optional digest-linked derived facts into:

- one honest, source-neutral PDF for an authorized BreachSAFE product host; and
- when requested by an entitled host, one standard verified `.epack` for Enterprise handoff.

It invokes a pinned official, components-disabled
[`locktivity/epack`](https://github.com/locktivity/epack) core executable for all Evidence Pack
mechanics. It does not fork ePack, copy its internals, import its Go module in M0, invent another
manifest, or implement a fallback archive.

## Contents

- [Boundary](#boundary)
- [Architecture](#architecture)
- [Seal command](#seal-command)
- [Current state](#current-state)
- [License](#license)

## Boundary

```text
QuReddy or another producer -> exact CycloneDX CBOM
                                      |
                         |------------+-------------|
                         v                          v
             Mint-OSCAL CBOM adapter      breachsafe-evidence (Go)
               exact OSCAL POA&M          CBOM -> ReportModel -> PDF
                         |                          |
                         |------------+-------------|
                                      v
                      exact CBOM + OSCAL + PDF bytes
                                      |
                         breachsafe-evidence (Go)
                      admission -> pinned epack-core
                           verify -> publish
                              |          |
                              v          v
                         exact PDF  verified .epack
                         download   Enterprise handoff
```

Collection, scanning, orchestration, authorization, interpretation, OSCAL generation, tenancy,
storage, retention, and signing trust policy are external. TAO remains independent and has no
runtime, schema, adapter, or milestone edge into this repository.

The same rendered PDF bytes are used for an authorized standalone download and pack inclusion.
The PDF presents observed inventory and producer-declared assertions from the exact CBOM, with
their authority labeled. It does not recompute Mint-OSCAL's readiness, risk, or control mapping;
Mint-derived conclusions and producer cross-checks require a digest-linked Mint POA&M and remain
labeled as derived or confirmed. The current Mint artifact does not embed its source CBOM digest;
[mint-oscal #126](https://github.com/paul007ex/breachsafe-mint-oscal/issues/126) blocks that M2 claim.
CBOM, JSON, and OSCAL inputs remain byte-for-byte producer artifacts. A valid pack proves only the
integrity or attestation policy actually verified; it does not prove evidence completeness, meaning,
or compliance. Distribution from a separately licensed product must respect this repository's
PolyForm terms or use a separately reviewed implementation boundary.

## Architecture

- [ADR 0002: pinned epack-core process boundary](docs/decisions/0002-use-pinned-epack-core-process-boundary.md)
- [ADR 0001: superseded direct public API decision](docs/decisions/0001-portable-evidence-pack-envelope.md)
- [System and package context](docs/architecture/evidence-pack-context.md)
- [Pinned compatibility record](docs/compatibility/evidence-pack-v1.md)
- [Machine-readable upstream pins](build/README.md)
- [Unpublished scratch image contract](build/README.md#unpublished-scratch-image-rehearsal)
- [Delivery requirements](docs/requirements/evidence-pack-plan.md)
- [Documentation index](docs/README.md)
- [Architecture issue #17](https://github.com/paul007ex/breachsafe-evidence/issues/17)
- [Go foundation issue #18](https://github.com/paul007ex/breachsafe-evidence/issues/18)
- [Product-host PDF integration issue #19](https://github.com/paul007ex/breachsafe-evidence/issues/19)

The design pattern is an artifact compiler pipeline with a transaction-script coordinator, a thin
imperative CLI, and one bounded process seam around the pre-1.0 official core executable. The
coordinator owns one ephemeral attempt and compensates every failure before atomic publication; it
is not a workspace or workflow engine. BreachSAFE packages remain internal until a named external
Go caller justifies a reviewed public contract. The official `epack-core` binary is both the
selected M0 runtime dependency and the interoperability verifier.

## Seal command

The selected M0 installation shape places the exact pinned, components-disabled `epack-core`
binary beside `breachsafe-evidence`. The coordinator resolves that real sibling itself; no request,
flag, environment variable, relative path, or `PATH` lookup selects executable code.

```bash
breachsafe-evidence seal <request.json
```

The exact schema-v1 request and receipts are documented in
[seal transport v1](docs/contracts/seal-v1.md). A successful command writes one path-free
`published` receipt to stdout. A pre-publication failure leaves stdout empty and writes one stable
failure document to stderr. Invalid commands and requests exit 2, operational failures exit 1,
the full-command deadline exits 124, and cancellation exits 130.

Publication and receipt delivery cannot be one atomic operation. If the pack commits but stdout is
broken, the command writes the same complete and truthful `published` receipt to stderr when
possible and exits 74. The authorized host must inspect its already-known destination before any
retry; the command never labels a committed pack failed.

## Current state

ADR 0002 and the GitHub milestone graph define the selected design. The CLI exposes help, version,
and the exact `seal` vertical slice. The internal issue #8 process seam admits only the four compiled
official-core identities, freezes fixed build/verify argv and environment, bounds diagnostics,
honors caller cancellation, and validates strict machine results. The issue #3 admission slice independently
opens each exact CBOM, OSCAL, and PDF source once, enforces the accepted role/path/byte/digest
contract, and creates deterministic private copies without replacing an existing path. Issue #3's
publication slice independently validates a private staging pack and uses the supported kernel's
atomic no-replace rename, preserving both staging and every existing destination on failure. The
internal attempt coordinator now preflights one request, creates a same-filesystem private attempt
directory, admits the inputs, calls official build and integrity verification, bounds and hashes the
verified output, removes pre-publication state, and atomically publishes it. It records the official
semantic `pack_digest` separately from the exact outer-file SHA-256 because repeated official builds
are not byte-reproducible. An internal schema-v1 adapter now strictly bounds and decodes the exact
three-role request, preserves explicit non-authenticated correlation state, and constructs
deterministic path-free success/failure documents. The executable now covers stdin decoding,
SIGINT/SIGTERM cancellation, sibling-core discovery, transaction invocation, exact stream writes,
and stable exits. Machine-readable locks pin the official components-disabled ePack v0.3.0 artifacts, signed
provenance, Apache attribution bytes, and the complete Draft candidate/vector allowlist. No upstream
binary or implementation source is checked in, and no runtime downloader exists. A fail-closed
assembler and copy-only Dockerfile now produce the selected four-layer `scratch` image from
qualified release bytes. The image runs both executables as numeric nonroot, has no shell or package
manager, and exposes one private output volume seed. CI proves reproducible OCI assembly and exact
configuration without uploading or pushing an image. The inherited scaffold remains retired under
a non-runtime archive. The Go PDF renderer remains a separate, evidence-gated dependency choice
under issue #5.

M0 remains open for compatibility/conformance disposition under issues #3 and #10. Distribution is
separately blocked by the official core vulnerability findings in
[#31](https://github.com/paul007ex/breachsafe-evidence/issues/31) and incomplete compiled-dependency
attribution in [#32](https://github.com/paul007ex/breachsafe-evidence/issues/32). A green scratch
image rehearsal is not release approval.

The exact request and receipt are documented in
[seal transport v1](docs/contracts/seal-v1.md). The receipt stays outside the standard pack and
distinguishes semantic pack identity from downloaded file identity.

The minimum local gates are:

```bash
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go mod verify
govulncheck ./...
reuse lint
```

See [CLAUDE.md](CLAUDE.md) for repository invariants and
[CONTRIBUTING.md](CONTRIBUTING.md) for the issue/branch/PR workflow.

## License

All BreachSAFE-owned files are licensed under
`PolyForm-Noncommercial-1.0.0`. This repository is source-available for permitted noncommercial use;
it is not open source, and commercial use requires a separate license from BreachSAFE. Third-party
material keeps its own license and attribution. Historical Apache-2.0 grants remain effective for
copies previously received under those terms; the current license does not revoke them.
