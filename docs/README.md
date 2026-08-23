<!-- SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0 -->
# BreachSAFE Evidence documentation

This index separates accepted architecture, verified compatibility observations, delivery
requirements, and contributor policy. No end-user tutorial or command reference exists because the
Go foundation and public contract have not shipped.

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

- [ADR 0001](decisions/0001-portable-evidence-pack-envelope.md): accepted Go-native compiler
  decision, scored alternatives, pressure evidence, and consequences.
- [System and package context](architecture/evidence-pack-context.md): ownership, dependency
  direction, consumer paths, proposed tree, and milestones.
- [ADR template](decisions/TEMPLATE.md): required structure for later non-surgical decisions.

## Compatibility and requirements

- [Evidence Pack compatibility record](compatibility/evidence-pack-v1.md): pinned authorities,
  executable observations, conflicts, and claim limits.
- [Delivery requirements](requirements/evidence-pack-plan.md): traceable M0, M1, and M2 requirements
  with issue ownership and acceptance evidence.

## Contributor policy

- [Contributing](../CONTRIBUTING.md): issue, branch, ADR, dependency, and gate workflow.
- [Review bar](../REVIEW.md): severity and required review lenses.
- [Security policy](../SECURITY.md): private reporting, threat boundary, and enforced checks.

## Documentation status

| Surface | Claim class | Evidence |
|---|---|---|
| Go architecture | Accepted design | ADR 0001 and issue #17 |
| Public ePack API interoperability | Verified in isolated probe | Compatibility record |
| QuReddy CBOM to Mint POA&M | Verified with Mint 0.1.13 semantic checks | Compatibility record |
| Go repository foundation | Planned and blocking | Issue #18 |
| Go CycloneDX CBOM parser | Candidate observed; not accepted | Issue #4 |
| Go PDF renderer | Planned; candidate not accepted | Issue #5 |
| Authorized PDF consumer | Planned; license boundary required | Issue #19 |
| Enterprise composed pack | Planned | Issue #16 and EnXemble #274 |
| General Evidence Pack conformance | Blocked | Compatibility record conflicts and executable gaps |
