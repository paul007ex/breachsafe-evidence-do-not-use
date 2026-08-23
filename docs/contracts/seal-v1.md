<!-- SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0 -->
# Seal transport contract v1

- **Status:** implemented `breachsafe-evidence seal` command
- **Schema version:** `1`
- **Owners:** issues [#3](https://github.com/paul007ex/breachsafe-evidence/issues/3) and
  [#8](https://github.com/paul007ex/breachsafe-evidence/issues/8)
- **Decision:** [ADR 0002](../decisions/0002-use-pinned-epack-core-process-boundary.md)

This contract is the thin machine boundary around the existing internal composition transaction. It
is not an Evidence Pack manifest, pack profile, durable job, workspace, or public Go model.

```text
UNTRUSTED JSON                         VERIFIED RESULT

<= 1 MiB                              compose.SealResult
depth <= 32                                  |
    |                                        v
    v                              deterministic receipt v1
tokens: UTF-8 / syntax / depth              |
    |                                        +-- semantic pack digest
    v                                        +-- exact file SHA-256
duplicates rejected                          +-- verified input hashes
    |                                        +-- actual core identity
    v                                        `-- no filesystem paths
exact case-sensitive fields
    |
    v
typed DTO -> existing compose validation -> compose.Seal
```

## Command and deployment

```text
breachsafe-evidence seal
  stdin   one schema-v1 request
  stdout  one complete published receipt on delivered success
  stderr  one pre-commit failure document, or post-commit recovery receipt
```

`seal` accepts no flags or positional values. The executable resolves an exact `epack-core` sibling
from the real path of the running coordinator. It never accepts the core path through request JSON,
argv, the environment, a relative path, or `PATH`. The existing process seam then requires a
non-symlink regular executable with safe mode, exact platform size/SHA-256, exact native identity,
and components disabled. The supported release bundle or image must make that directory immutable;
sibling resolution and repeated hashing alone do not eliminate same-UID path-to-exec replacement.

SIGINT and SIGTERM cancel the command context. One five-minute outer deadline covers stdin decode
and the composition transaction; a shorter caller deadline wins. The bounded decoder runs in one
process-scoped worker so cancellation can return even when an OS stdin read cannot be interrupted.
The CLI is a short-lived executable, not a reusable server API; process exit ends a still-blocked
read worker after cancellation. The official child is killed and waited for by the existing process
seam before private-attempt compensation returns.

## Request

Every listed field is required. Field names are case-sensitive. Unknown, duplicate, omitted, or
wrong-case fields fail before the coordinator runs.

```json
{
  "schema_version": 1,
  "destination": "/authorized/output/scan.epack",
  "artifacts": [
    {
      "role": "cbom",
      "path": "/authorized/input/cbom.cdx.json",
      "sha256": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
    },
    {
      "role": "oscal",
      "path": "/authorized/input/poam.oscal.json",
      "sha256": "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
    },
    {
      "role": "pdf",
      "path": "/authorized/input/report.pdf",
      "sha256": "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
    }
  ],
  "producer_versions": {
    "qureddy": "1.7.0",
    "mint_oscal": "0.1.13"
  },
  "correlation": {
    "oscal_to_cbom": "caller_asserted"
  }
}
```

The encoded document is at most 1,048,576 bytes and JSON nesting is at most 32 containers. The
adapter accepts one JSON value, valid UTF-8, and the exact object shapes above. It then delegates
artifact-role, absolute-path, 4,096-byte path, lowercase SHA-256, producer-value, and destination
syntax policy to the existing composition, core, and publication validators. It accesses no file
and launches no child.

`oscal_to_cbom` accepts only:

- `not_claimed`: the caller makes no derivation claim; or
- `caller_asserted`: the authorized caller asserts a relationship, without authenticated proof.

Neither state means Mint cryptographically proved that the OSCAL was derived from those CBOM bytes.
Terms such as `verified` and `derived` are intentionally not accepted. The stream is fixed to
`breachsafe/evidence`; the BreachSAFE version comes from the running binary; and the approved
`epack-core` path remains trusted deployment configuration outside this document.

## Success receipt

Success produces a deterministic compact JSON object followed by one newline. The fixed-order
`inputs` array is CBOM, OSCAL, then PDF, regardless of request order.

```json
{
  "schema_version": 1,
  "status": "published",
  "stream": "breachsafe/evidence",
  "pack": {
    "semantic_digest": "sha256:dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd",
    "file_sha256": "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
    "bytes": 11210
  },
  "inputs": [
    {"role": "cbom", "sha256": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
    {"role": "oscal", "sha256": "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"},
    {"role": "pdf", "sha256": "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"}
  ],
  "input_bytes": 124137,
  "artifact_count": 3,
  "correlation": {"oscal_to_cbom": "caller_asserted"},
  "breachsafe": {
    "version": "1.2.3",
    "commit": "0123456789abcdef0123456789abcdef01234567",
    "go_version": "go1.26.6"
  },
  "epack_core": {
    "version": "0.3.0",
    "commit": "878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8",
    "spec_commit": "9b44a84b5fbf23103e0240e148f5678667aa2613",
    "build_date": "unknown",
    "go_version": "go1.26.0",
    "os": "linux",
    "arch": "arm64",
    "components_enabled": false,
    "artifact_sha256": "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff",
    "artifact_size": 19726498
  },
  "workspace_removed": true
}
```

The semantic digest and exact outer-file SHA-256 are different identities. The receipt contains no
timestamp, source path, destination path, private attempt path, human verdict, authenticity claim,
compliance claim, or pack-format extension. The authorized caller already knows its destination;
omitting host topology makes the receipt safer to persist or log. The receipt stays outside the
standard Evidence Pack.

## Failure document

A failure before publication emits no success receipt: stdout stays empty and stderr receives one
compact JSON object followed by one newline.

```json
{
  "schema_version": 1,
  "status": "failed",
  "error": {
    "code": "epack_build_failed",
    "epack": {
      "operation": "build",
      "exit_code": 9,
      "diagnostics": {
        "stdout": "<redacted>",
        "stderr": "core failed",
        "stdout_truncated": true,
        "stderr_truncated": false
      }
    }
  }
}
```

`epack` is `null` for non-core failures. The primary stable transport, composition, publication, or
core code is preserved. A cleanup error stays primary even when a nested core error contributes
diagnostics. Each diagnostic string is re-bounded to 65,536 bytes after the process seam's existing
redaction; invalid UTF-8 is normalized and a byte limit never splits a rune without marking the
diagnostic truncated. Request, destination, workspace, and raw Go cause text are never added by this
layer.

Transport-owned v1 codes are:

| Code | Meaning |
| --- | --- |
| `request_read_failed` | The bounded reader failed before a complete document was available. |
| `request_too_large` | Encoded input exceeded 1,048,576 bytes. |
| `request_depth_exceeded` | JSON container depth exceeded 32. |
| `request_duplicate_field` | An object repeated the same decoded field name. |
| `request_invalid_json` | Input was empty, invalid UTF-8/JSON, or had a trailing value. |
| `request_invalid_shape` | Required exact fields or JSON value types did not match schema v1. |
| `request_unsupported_version` | `schema_version` was not `1`. |
| `request_invalid` | Typed values violated artifact, producer, correlation, or destination policy. |
| `internal_error` | An unclassified internal or output-writer failure occurred. |

After decode, the existing `admission_*`, `seal_*`, `publish_*`, and `epack_*` namespaces pass
through without classification by human message text. For a core failure, `operation` is one of the
fixed `configure`, `version`, `build`, or `verify` operations and `exit_code` is the observed child
status or `-1` when no child status exists.

## Exit and delivery contract

| Outcome | stdout | stderr | Exit |
| --- | --- | --- | ---: |
| Help, version, or published receipt delivered | requested document | empty | 0 |
| Invalid command or schema-v1 request | empty | usage text or failure JSON | 2 |
| Operational failure before publication | empty | failure JSON | 1 |
| Full-command deadline before publication | empty | failure JSON | 124 |
| Cancellation before publication | empty | failure JSON | 130 |
| Pack published but primary receipt delivery failed | may contain a prefix | complete published receipt when writable | 74 |

The CLI encodes a complete document in memory and exact-writes it; a legal short write is completed,
while zero progress or an error is detected. It ignores SIGPIPE so a closed stdout becomes an
observable write error instead of an ambiguous signal-141 death after commit. Because pack
publication and process-stream delivery cannot be atomic, a post-commit stdout failure replays the
same complete `published` receipt to stderr and exits 74. It never emits `{status:"failed"}` for a
pack that is already visible. If both output descriptors fail, the authorized host must inspect its
known destination before retrying.
