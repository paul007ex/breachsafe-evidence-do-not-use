<!-- SPDX-License-Identifier: Apache-2.0 -->
# BreachSAFE Evidence

Render source-neutral BreachSAFE evidence reports and invoke pinned upstream `epack` where a portable
Evidence Pack is required.

Upstream `epack` is the sole implementation for pack building, manifests, path validation, hashing,
ZIP handling, verification, extraction, merge, signing, components, locks, registries, and remotes.
This project adds only domain capability that `epack` does not provide, initially the shared
ReportLab PDF report and a minimal Python process invocation. It contains no BagIt or custom pack
fallback.

Open source under **Apache-2.0**.

A BreachSAFE Quantum Platform (BQP) `python-cli` component, scaffolded from
[`paul007ex/breachsafe-common/scaffold`](https://github.com/paul007ex/breachsafe-common/tree/main/scaffold).

Architecture is tracked in [ADR 0001](docs/decisions/0001-portable-evidence-pack-envelope.md), the
[system context](docs/architecture/evidence-pack-context.md), and the
[compatibility record](docs/compatibility/evidence-pack-v1.md). The ADR remains Proposed while its
conformance and isolated-component-execution gates are open; the epack-only ownership rule is fixed.

## Requirements

- Python 3.14
- [`uv`](https://github.com/astral-sh/uv)

## Develop

```bash
just setup            # uv venv --python 3.14 + uv pip install -e '.[dev]'
just gates            # lint, format-check, typecheck, arch, test (>= 95% cov), sast, deps, reuse
uv run breachsafe-evidence
```

## Test harness

This repo ships a layered, mostly-black-box test harness:

- **Unit** — `just test` (pytest, coverage floor 95%).
- **Property** — `tests/property/` (hypothesis) invariants over generated inputs.
- **Black-box CLI** — `just test-cli` runs `tests/cli/*.bats` (bats-core) against the installed
  `breachsafe-evidence` console script. bats is provided by the breachsafe-container image; install
  locally with `brew install bats-core`.
- **Architecture** — `just arch` (import-linter contracts in `pyproject.toml`).
- **Reporting** — `just test-report` writes `.allure-results`; the Allure CLI viewer ships in the
  workbench image (`allure serve .allure-results`).
- **Fuzzing** — atheris harnesses in `tests/fuzz/` (see below).
- **Mutation (opt-in)** — `just mutate` (mutmut) for security/validation-critical modules.

## Run

```bash
uv run breachsafe-evidence
# or
uv run python -m breachsafe_evidence
```

## Security posture & fuzzing

This repo carries a SHA-pinned, least-privilege security-posture layer:

- **OpenSSF Scorecard** and **CodeQL** (`security-extended`) run on a schedule and on PRs.
- **Fuzzing** uses shared [Atheris](https://github.com/google/atheris) harnesses in
  [`tests/fuzz/`](tests/fuzz/), consumed by two tiers: **ClusterFuzzLite** runs per-PR in CI for
  every repo; **Google OSS-Fuzz** provides hosted continuous fuzzing for Apache/OSS repos after a
  one-time onboarding PR (`oss-fuzz/`, generated for Apache repos only). PolyForm repos rely on
  ClusterFuzzLite. Write a harness once; both tiers use it.
- **Commit `uv.lock`.** Run `just lock` and commit the result — CI runs `uv sync --locked` and
  OpenSSF Scorecard's Pinned-Dependencies check both require a committed lockfile.

## Contributing

Read [`CLAUDE.md`](CLAUDE.md) for the inherited invariants and process rules, and
[`CONTRIBUTING.md`](CONTRIBUTING.md) for the workflow. Non-surgical changes require a decision
record under [`docs/decisions/`](docs/decisions/). Report vulnerabilities per
[`SECURITY.md`](SECURITY.md).

## Staying in sync with the template

```bash
just template-update   # uvx copier update --trust
```
