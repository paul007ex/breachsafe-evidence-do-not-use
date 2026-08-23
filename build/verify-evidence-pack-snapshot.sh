#!/usr/bin/env bash
# SPDX-FileCopyrightText: BreachSAFE
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
readonly lock_file="${script_dir}/evidence-pack-spec.lock.json"
readonly allowlist_file="${script_dir}/evidence-pack-spec-files.sha256"

[[ $# -eq 1 ]] || {
  echo "usage: $0 EVIDENCE_PACK_CHECKOUT" >&2
  exit 64
}
[[ -d "$1/.git" || -f "$1/.git" ]] || {
  echo "not a Git checkout: $1" >&2
  exit 66
}
checkout_dir="$(cd "$1" && pwd -P)"

sha256_file() {
  if command -v sha256sum >/dev/null; then
    sha256sum "$1" | awk '{print $1}'
    return
  fi
  shasum -a 256 "$1" | awk '{print $1}'
}

expected_commit="$(jq -r '.commit' "${lock_file}")"
actual_commit="$(git -C "${checkout_dir}" rev-parse HEAD)"
[[ "${actual_commit}" == "${expected_commit}" ]] || {
  echo "Evidence Pack checkout commit ${actual_commit}, want ${expected_commit}" >&2
  exit 65
}

expected_repository_tree="$(jq -r '.repository_tree_sha1' "${lock_file}")"
expected_spec_tree="$(jq -r '.specification.tree_sha1' "${lock_file}")"
expected_vector_tree="$(jq -r '.vectors.tree_sha1' "${lock_file}")"
[[ "$(git -C "${checkout_dir}" rev-parse 'HEAD^{tree}')" == "${expected_repository_tree}" ]]
[[ "$(git -C "${checkout_dir}" rev-parse 'HEAD:spec/v1')" == "${expected_spec_tree}" ]]
[[ "$(git -C "${checkout_dir}" rev-parse 'HEAD:test-vectors')" == "${expected_vector_tree}" ]]

expected_allowlist_digest="$(jq -r '.vectors.allowlist_sha256' "${lock_file}")"
[[ "$(sha256_file "${allowlist_file}")" == "${expected_allowlist_digest}" ]] || {
  echo "Evidence Pack allowlist SHA-256 mismatch" >&2
  exit 65
}

scratch_dir="$(mktemp -d "${TMPDIR:-/tmp}/breachsafe-spec-pin.XXXXXX")"
cleanup() {
  rm -rf -- "${scratch_dir}"
}
trap cleanup EXIT

awk '!/^#/ && NF { print $2 }' "${allowlist_file}" >"${scratch_dir}/expected-files.txt"
(
  cd "${checkout_dir}"
  find LICENSE NOTICE spec/v1 test-vectors -type f -print | LC_ALL=C sort
) >"${scratch_dir}/actual-files.txt"
diff -u "${scratch_dir}/expected-files.txt" "${scratch_dir}/actual-files.txt"

expected_file_count="$(jq -r '.vectors.allowlist_file_count' "${lock_file}")"
actual_file_count="$(wc -l <"${scratch_dir}/actual-files.txt" | tr -d '[:space:]')"
[[ "${actual_file_count}" == "${expected_file_count}" ]] || {
  echo "Evidence Pack allowlist has ${actual_file_count} files, want ${expected_file_count}" >&2
  exit 65
}

while read -r expected_digest file_name; do
  [[ -n "${expected_digest}" && -n "${file_name}" ]] || continue
  actual_digest="$(sha256_file "${checkout_dir}/${file_name}")"
  [[ "${actual_digest}" == "${expected_digest}" ]] || {
    echo "Evidence Pack snapshot SHA-256 mismatch: ${file_name}" >&2
    exit 65
  }
done < <(awk '!/^#/ && NF { print $1, $2 }' "${allowlist_file}")

git -C "${checkout_dir}" diff --quiet "${expected_commit}" -- LICENSE NOTICE spec/v1 test-vectors || {
  echo "Evidence Pack snapshot contains tracked modifications" >&2
  exit 65
}

jq -cn \
  --arg result "verified" \
  --arg commit "${expected_commit}" \
  --arg allowlist_sha256 "${expected_allowlist_digest}" \
  --argjson file_count "${actual_file_count}" \
  --argjson passed "$(jq -r '.vectors.recorded_results.passed' "${lock_file}")" \
  --argjson skipped "$(jq -r '.vectors.recorded_results.skipped' "${lock_file}")" \
  --argjson failed "$(jq -r '.vectors.recorded_results.failed' "${lock_file}")" \
  '{result: $result, commit: $commit, file_count: $file_count,
    allowlist_sha256: $allowlist_sha256,
    recorded_results: {passed: $passed, skipped: $skipped, failed: $failed},
    conformance_claim: false}'
