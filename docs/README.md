<!-- SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0 -->
# BreachSAFE Evidence documentation

This index separates accepted architecture, verified compatibility observations, delivery
requirements, and contributor policy. No end-user tutorial or product sealer command reference
exists because the versioned request/receipt adapter is still internal and has no CLI surface, and
the product does not yet render reports.

## Contents

- [Orientation](#orientation)
- [Architecture and decisions](#architecture-and-decisions)
- [Compatibility and requirements](#compatibility-and-requirements)
- [Contributor policy](#contributor-policy)
- [Documentation status](#documentation-status)

## Orientation

- [Repository README](../README.md): purpose, boundary, status, and navigation.
- [Agent guidance](../CLAUDE.md): repository invariants, Go conventions, and working gates.

## Architecture and decisions

- [ADR 0002](decisions/0002-use-pinned-epack-core-process-boundary.md): current pinned-core
  process decision, scored alternatives, pressure evidence, and consequences.
- [ADR 0001](decisions/0001-portable-evidence-pack-envelope.md): superseded direct public Go API
  decision retained for history.
- [System and package context](architecture/evidence-pack-context.md): ownership, dependency
  direction, consumer paths, proposed tree, and milestones.
- [Internal seal transport v1](contracts/seal-v1.md): exact bounded request, success receipt, and
  failure document contract awaiting CLI wiring.
- [ADR template](decisions/TEMPLATE.md): required structure for later non-surgical decisions.

## Compatibility and requirements

- [Evidence Pack compatibility record](compatibility/evidence-pack-v1.md): pinned authorities,
  executable observations, conflicts, and claim limits.
- [Machine-readable upstream pins](../build/README.md): build-time assets, verification order, and
  the no-runtime-download boundary.
- [Delivery requirements](requirements/evidence-pack-plan.md): traceable M0 through M3 requirements
  with issue ownership and acceptance evidence.

## Contributor policy

- [Contributing](../CONTRIBUTING.md): issue, branch, ADR, dependency, and gate workflow.
- [Review bar](../REVIEW.md): severity and required review lenses.
- [Security policy](../SECURITY.md): private reporting, threat boundary, and enforced checks.

## Documentation status

| Surface | Claim class | Evidence |
| --- | --- | --- |
| Go architecture | Accepted design | ADR 0002 and issue #17 |
| Official core real-artifact path | Verified in host and hardened-container probes | Compatibility record |
| Public ePack API fallback | Verified in isolated probe; not selected for M0 | Compatibility record |
| QuReddy CBOM to Mint POA&M | Verified with Mint 0.1.13 semantic checks | Compatibility record |
| Go foundation through bounded request/receipt adapter | Implemented internally; no user sealer command | Issues #18, #6, #8, and #3; seal transport v1 |
| Go CycloneDX CBOM parser | Candidate observed; not accepted | Issue #4 |
| Go PDF renderer | Planned; candidate not accepted | Issue #5 |
| Authorized PDF consumer | Planned; license boundary required | Issue #19 |
| Enterprise composed pack | Planned | Issue #16 and EnXemble #274 |
| Signing and trust policy | Planned after M2 | Issue #20 |
| General Evidence Pack conformance | Blocked | Compatibility record conflicts and executable gaps |
