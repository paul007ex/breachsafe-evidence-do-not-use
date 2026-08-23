# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
"""Atheris fuzz harnesses for BreachSAFE Evidence's untrusted-input parsers.

Each ``fuzz_*.py`` module is a standalone libFuzzer/Atheris entrypoint, not a
pytest test: the ``fuzz_`` filename prefix keeps pytest from collecting them,
and ``atheris`` is an optional (fuzz-only) dependency imported behind a guard.
See ``tests/fuzz/README.md`` for how to run them locally.
"""
