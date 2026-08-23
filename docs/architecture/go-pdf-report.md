<!-- SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0 -->

# Go Community PDF report compiler

This implementation is the first product slice of the evidence compiler: it admits an exact
QuReddy scan JSON and CycloneDX CBOM, projects them into a validated source-neutral model, and
renders a deterministic Community Single-Scan PDF with Codeberg FPDF.

## Source tree

```text
cmd/evidence-report/       thin CLI and exit boundary
internal/admission/        bounded JSON admission and cross-artifact correlation
internal/assets/           embedded first-party fonts and visual assets
internal/evidence/         validated renderer-neutral report facts
internal/evidenceapp/      one admission, one render, one result receipt
internal/evidencepdf/      A4/Letter layout, design tokens, tables, pagination, FPDF adapter
internal/fault/            stable error categories
internal/output/           no-clobber PDF/result publication
examples/                  request fixture
```

The PDF compiler deliberately has no ePack dependency. The exact PDF and RenderResult are
downstream inputs to the official ePack CLI/API. This keeps envelope mechanics owned by ePack and
keeps report semantics owned here.

## Contract boundaries

- QuReddy JSON and CycloneDX remain authoritative input artifacts.
- `internal/admission` is the anti-corruption layer; producer-specific fields do not leak into the
  report model.
- `internal/evidence` owns facts, authority labels, validation, and canonical model digests.
- `internal/evidencepdf` owns presentation only. It cannot upgrade `UNKNOWN` or inferred evidence.
- The RenderResult records input and output digests for same-run correlation.

## Verification

```sh
GOTOOLCHAIN=go1.26.6 CGO_ENABLED=0 go test ./...
GOTOOLCHAIN=go1.26.6 CGO_ENABLED=0 go test -race ./...
go mod verify
```

Generated PDFs, ePacks, scan artifacts, binaries, and rendered page images belong in a versioned
run directory outside the source tree (for example, `/Users/paul/Downloads/codex-2/`). They are not
source fixtures and must not be committed here.
