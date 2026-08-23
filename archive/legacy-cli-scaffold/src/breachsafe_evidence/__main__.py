# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
"""Command-line entry point for BreachSAFE Evidence."""

from __future__ import annotations

import argparse

from breachsafe_evidence import __version__, greeting


def main(argv: list[str] | None = None) -> int:
    """Run the breachsafe-evidence command-line interface.

    Args:
        argv: Argument vector (defaults to ``sys.argv[1:]``). Pass an explicit
            list in tests so parsing is hermetic.

    Returns:
        The process exit code; ``0`` indicates success.
    """
    parser = argparse.ArgumentParser(
        prog="breachsafe-evidence",
        description="Build and validate portable, source-neutral BreachSAFE evidence packs.",
    )
    parser.add_argument(
        "--version",
        action="version",
        version=f"%(prog)s {__version__}",
    )
    parser.parse_args(argv)
    print(greeting("BreachSAFE Evidence"))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
