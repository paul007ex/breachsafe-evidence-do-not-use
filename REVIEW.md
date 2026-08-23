<!-- SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0 -->
# BreachSAFE Evidence code-review bar

Reviews lead with concrete findings: severity, file and line, failing invariant, reproduction or
evidence, and the smallest correction. Advisory automation never substitutes for blocking local and
CI gates.

## Severity

| Severity | Meaning | Disposition |
|---|---|---|
| Critical | Memory safety failure, arbitrary file write/read, auth bypass, secret exposure, remote execution, or false security/compliance result. | Must fix before merge. |
| Important | Correctness bug, missing bound at an untrusted boundary, swallowed error, dropped evidence, unsafe publication, dependency-boundary breach, or weakened security/release gate. | Fix or explicitly defer to an accepted blocking issue. |
| Minor | Maintainability, naming, duplication, or test weakness without current incorrect behavior. | Fix when cheap or track. |
| Nit | Subjective presentation with no behavior or maintenance impact. | Optional. |

## Required review lenses

1. **Scope and decision fidelity.** Confirm an issue exists, the diff implements its accepted
   outcome, and every non-surgical change has a scored ADR and pressure evidence.
2. **No retired path.** Nothing under `archive/legacy-cli-scaffold/` is imported, executed,
   packaged, tested, released, or used to justify a green check.
3. **epack ownership.** Reject imports of epack internals, copied pack code, custom manifest/path/
   ZIP/hash/verify/extract/merge/sign behavior, and full component/runtime dependencies.
4. **Boundary correctness.** Strictly bound request bytes, counts, sizes, nesting, destinations,
   output, diagnostics, cancellation, temporary files, and atomic publication.
5. **Evidence truth.** Missing, failed, partial, unavailable, conflicting, and `UNKNOWN` remain
   distinct. Integrity, authenticity, authorization, meaning, completeness, and compliance are not
   conflated.
6. **Go correctness.** Context, ownership, concurrency, goroutine lifetime, error identity, race
   safety, and deterministic output are visible and tested.
7. **Test quality.** A test must execute the behavior it claims. Missing vectors, skips, empty
   corpora, log-only cases, and unasserted golden output do not count as passes.
8. **Dependency and release integrity.** Verify pins, sums, module graph, licenses, vulnerabilities,
   CGO claims, supported targets, SBOM/checksum/provenance evidence, and upstream notices.
9. **PDF proof.** Review extracted text and rendered page images, not syntax alone. Check long tables,
   Unicode/fonts, links/metadata, empty and adversarial data, pagination, and stated accessibility or
   archival limits.

Generated release artifacts and pinned upstream vector snapshots are reviewed for provenance,
digest, license, and reproducibility instead of line-by-line style. Formatting belongs to `gofmt`.
