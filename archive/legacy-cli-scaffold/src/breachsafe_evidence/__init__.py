# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
"""Top-level package for BreachSAFE Evidence."""

from __future__ import annotations

__version__ = "0.0.1"


def greeting(name: str) -> str:
    """Return the BreachSAFE Evidence greeting line for ``name``.

    A small pure function used by the CLI and exercised by the property-based
    tests as a template for testing real pure functions.

    Args:
        name: The subject of the greeting.

    Returns:
        A greeting string that always contains ``name``.
    """
    return f"hello, {name} -- from breachsafe_evidence"
