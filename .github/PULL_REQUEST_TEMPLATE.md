<!-- SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0 -->

## Outcome

<!-- State the observable result and why it belongs in this repository. -->

## Related issue

Fixes #

## Change type

- [ ] feature
- [ ] fix
- [ ] documentation
- [ ] test
- [ ] refactor
- [ ] build/dependency
- [ ] CI/release
- [ ] security

## Decision fidelity

- [ ] The diff matches the issue's accepted outcome and stays one concern.
- [ ] This is surgical, or the linked ADR contains a scored options table, steelman/kill shots,
      `/tmp/go-pressuretest/` evidence, consequences, and acceptance gates.
- [ ] No active code imports, executes, packages, tests, or releases archived scaffold material.
- [ ] No epack internal/full-runtime import, copied pack logic, custom envelope, BagIt, or fallback
      was added.
- [ ] BreachSAFE packages remain internal, or a named external Go caller and reviewed public contract
      are linked.
- [ ] Collection, TAO, interpretation, OSCAL generation, tenancy, storage, entitlement, and trust
      policy remain outside unless a separate accepted decision explicitly admits them.
- [ ] First-party evidence files remain PolyForm Noncommercial; third-party licenses, attribution,
      and historical grants remain intact.

## Evidence and gates

Record PASS, FAIL, or NOT RUN with a reason and link artifacts/logs.

- [ ] `go fmt ./...`:
- [ ] `go vet ./...`:
- [ ] selected linter:
- [ ] `go test ./...`:
- [ ] `go test -race ./...`:
- [ ] focused fuzz smoke:
- [ ] `go mod verify` and replace/workspace/vendor audit:
- [ ] module and compiled-package counts, reconciled to the accepted baseline:
- [ ] `govulncheck ./...`:
- [ ] import-boundary guard:
- [ ] `reuse lint`:
- [ ] secret scan:
- [ ] CGO-disabled supported-target builds:
- [ ] SBOM/checksum/provenance dry-run, when release-affecting:
- [ ] `git diff --check`:

For epack changes:

- [ ] exact module/spec/vector pins and discovery counts recorded;
- [ ] real CBOM/OSCAL/JSON/PDF bytes round-trip exactly;
- [ ] output independently observed with the pinned official core binary;
- [ ] adversarial archive, limits, cancellation, cleanup, and atomic-publication matrix executed.
- [ ] ADR numeric ceilings execute at the exact boundary and fail one unit beyond it.

For PDF changes:

- [ ] dependency/license/module review complete;
- [ ] extracted-text and rendered-page image matrix inspected;
- [ ] long, empty, Unicode, adversarial, table, and multipage fixtures pass;
- [ ] accessibility, PDF/A, metadata, font, link/bookmark, and encryption limits recorded;
- [ ] the same rendered bytes serve download and pack input.

## Reviewer focus / deferred work

<!-- Name risks, open questions, and issue-linked deferrals. -->

## Contributor affirmation

- [ ] I read `CONTRIBUTING.md`, can license this contribution under
      `PolyForm-Noncommercial-1.0.0`, included provenance for third-party material, used a DCO
      sign-off, and agree to the Code of Conduct.
