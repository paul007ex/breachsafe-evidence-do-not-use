#!/usr/bin/env bash
# SPDX-FileCopyrightText: BreachSAFE
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
readonly lock_file="${script_dir}/epack-core.lock.json"

usage() {
  echo "usage: $0 ASSET_DIRECTORY GOOS GOARCH" >&2
  exit 64
}

[[ $# -eq 3 ]] || usage

readonly supplied_assets_dir="$1"
readonly target_os="$2"
readonly target_arch="$3"
[[ -d "${supplied_assets_dir}" ]] || {
  echo "asset directory does not exist: ${supplied_assets_dir}" >&2
  exit 66
}
assets_dir="$(cd "${supplied_assets_dir}" && pwd -P)"

case "${target_os}/${target_arch}" in
  darwin/amd64 | darwin/arm64 | linux/amd64 | linux/arm64) ;;
  *)
    echo "unsupported ePack core platform: ${target_os}/${target_arch}" >&2
    exit 65
    ;;
esac

for required_command in jq uname awk wc tr mktemp cp chmod rm; do
  command -v "${required_command}" >/dev/null || {
    echo "required command is unavailable: ${required_command}" >&2
    exit 69
  }
done

sha256_file() {
  if command -v sha256sum >/dev/null; then
    sha256sum "$1" | awk '{print $1}'
    return
  fi
  shasum -a 256 "$1" | awk '{print $1}'
}

verify_file() {
  local file_name="$1"
  local expected_size="$2"
  local expected_digest="$3"
  local file_location="${assets_dir}/${file_name}"

  [[ "${file_name}" != */* && -f "${file_location}" && ! -L "${file_location}" ]] || {
    echo "required regular asset is missing or unsafe: ${file_name}" >&2
    exit 66
  }
  local actual_size
  actual_size="$(wc -c <"${file_location}" | tr -d '[:space:]')"
  [[ "${actual_size}" == "${expected_size}" ]] || {
    echo "asset size mismatch: ${file_name}" >&2
    exit 65
  }
  local actual_digest
  actual_digest="$(sha256_file "${file_location}")"
  [[ "${actual_digest}" == "${expected_digest}" ]] || {
    echo "asset SHA-256 mismatch: ${file_name}" >&2
    exit 65
  }
}

artifact_count="$(jq -r --arg os "${target_os}" --arg arch "${target_arch}" \
  '[.artifacts[] | select(.goos == $os and .goarch == $arch)] | length' "${lock_file}")"
[[ "${artifact_count}" == "1" ]] || {
  echo "lock has ${artifact_count} entries for ${target_os}/${target_arch}" >&2
  exit 65
}

artifact_json="$(jq -cer --arg os "${target_os}" --arg arch "${target_arch}" \
  '.artifacts[] | select(.goos == $os and .goarch == $arch)' "${lock_file}")"
artifact_name="$(jq -r '.name' <<<"${artifact_json}")"
artifact_size="$(jq -r '.size' <<<"${artifact_json}")"
artifact_digest="$(jq -r '.sha256' <<<"${artifact_json}")"
provenance_name="$(jq -r '.provenance_name' <<<"${artifact_json}")"
provenance_size="$(jq -r '.provenance_size' <<<"${artifact_json}")"
provenance_digest="$(jq -r '.provenance_sha256' <<<"${artifact_json}")"
readonly expected_artifact_name="epack-core-${target_os}-${target_arch}"
[[ "${artifact_name}" == "${expected_artifact_name}" && \
  "${provenance_name}" == "${expected_artifact_name}.intoto.jsonl" ]] || {
  echo "lock contains an unsafe asset name" >&2
  exit 65
}

checksums_name="$(jq -r '.release.checksums.name' "${lock_file}")"
checksums_size="$(jq -r '.release.checksums.size' "${lock_file}")"
checksums_digest="$(jq -r '.release.checksums.sha256' "${lock_file}")"
verify_file "${checksums_name}" "${checksums_size}" "${checksums_digest}"
verify_file "${artifact_name}" "${artifact_size}" "${artifact_digest}"
verify_file "${provenance_name}" "${provenance_size}" "${provenance_digest}"

for license_name in LICENSE NOTICE; do
  license_count="$(jq -r --arg name "${license_name}" \
    '[.licenses[] | select(.name == $name)] | length' "${lock_file}")"
  [[ "${license_count}" == "1" ]] || {
    echo "lock does not contain exactly one ${license_name}" >&2
    exit 65
  }
  license_size="$(jq -r --arg name "${license_name}" \
    '.licenses[] | select(.name == $name) | .size' "${lock_file}")"
  license_digest="$(jq -r --arg name "${license_name}" \
    '.licenses[] | select(.name == $name) | .sha256' "${lock_file}")"
  verify_file "${license_name}" "${license_size}" "${license_digest}"
done

for checksum_subject in "${artifact_name}:${artifact_digest}" "${provenance_name}:${provenance_digest}"; do
  subject_name="${checksum_subject%%:*}"
  subject_digest="${checksum_subject#*:}"
  awk -v name="${subject_name}" -v digest="${subject_digest}" '
    $2 == name { count++; if ($1 != digest) bad = 1 }
    END { exit !(count == 1 && bad != 1) }
  ' "${assets_dir}/${checksums_name}" || {
    echo "official checksum list does not bind ${subject_name} exactly once" >&2
    exit 65
  }
done

readonly verifier="${SLSA_VERIFIER:-}"
[[ "${verifier}" == /* && -f "${verifier}" && ! -L "${verifier}" && -x "${verifier}" ]] || {
  echo "SLSA_VERIFIER must name an absolute regular executable" >&2
  exit 69
}
expected_verifier_version="$(jq -r '.slsa.verifier_version' "${lock_file}")"
verifier_version="$("${verifier}" version 2>&1 | awk '$1 == "GitVersion:" { print $2 }')"
[[ "${verifier_version}" == "${expected_verifier_version}" ]] || {
  echo "slsa-verifier version ${verifier_version:-unknown}, want ${expected_verifier_version}" >&2
  exit 65
}

scratch_dir="$(mktemp -d "${TMPDIR:-/tmp}/breachsafe-epack-pin.XXXXXX")"
cleanup() {
  rm -rf -- "${scratch_dir}"
}
trap cleanup EXIT

source_uri="$(jq -r '.slsa.source_uri' "${lock_file}")"
source_tag="$(jq -r '.slsa.source_tag' "${lock_file}")"
source_commit="$(jq -r '.source.commit' "${lock_file}")"
builder_id="$(jq -r '.slsa.builder_id' "${lock_file}")"
"${verifier}" verify-artifact "${assets_dir}/${artifact_name}" \
  --provenance-path "${assets_dir}/${provenance_name}" \
  --source-uri "${source_uri}" \
  --source-tag "${source_tag}" \
  --print-provenance >"${scratch_dir}/provenance.json"

jq -e \
  --arg name "${artifact_name}" \
  --arg digest "${artifact_digest}" \
  --arg commit "${source_commit}" \
  --arg tag "${source_tag}" \
  --arg builder "${builder_id}" '
    (.subject | length) == 1 and
    .subject[0].name == $name and
    .subject[0].digest.sha256 == $digest and
    .predicate.builder.id == $builder and
    .predicate.invocation.configSource.uri ==
      ("git+https://github.com/locktivity/epack@refs/tags/" + $tag) and
    .predicate.invocation.configSource.digest.sha1 == $commit and
    any(.predicate.materials[];
      .uri == ("git+https://github.com/locktivity/epack@refs/tags/" + $tag) and
      .digest.sha1 == $commit)
  ' "${scratch_dir}/provenance.json" >/dev/null

case "$(uname -s)/$(uname -m)" in
  Darwin/x86_64) readonly host_platform="darwin/amd64" ;;
  Darwin/arm64) readonly host_platform="darwin/arm64" ;;
  Linux/x86_64) readonly host_platform="linux/amd64" ;;
  Linux/aarch64 | Linux/arm64) readonly host_platform="linux/arm64" ;;
  *)
    echo "unsupported verification host: $(uname -s)/$(uname -m)" >&2
    exit 69
    ;;
esac
[[ "${host_platform}" == "${target_os}/${target_arch}" ]] || {
  echo "native identity check requires ${target_os}/${target_arch}; host is ${host_platform}" >&2
  exit 65
}

cp "${assets_dir}/${artifact_name}" "${scratch_dir}/epack-core"
chmod 0555 "${scratch_dir}/epack-core"
"${scratch_dir}/epack-core" version --json >"${scratch_dir}/version.json"

expected_version="$(jq -r '.expected_version.version' "${lock_file}")"
expected_go_version="$(jq -r '.expected_version.go_version' "${lock_file}")"
expected_build_date="$(jq -r '.expected_version.build_date' "${lock_file}")"
jq -e \
  --arg os "${target_os}" \
  --arg arch "${target_arch}" \
  --arg version "${expected_version}" \
  --arg commit "${source_commit}" \
  --arg go_version "${expected_go_version}" \
  --arg build_date "${expected_build_date}" '
    keys == ["arch", "build_date", "commit", "components_enabled", "go_version", "os", "version"] and
    .os == $os and .arch == $arch and .version == $version and .commit == $commit and
    .go_version == $go_version and .build_date == $build_date and
    .components_enabled == false
  ' "${scratch_dir}/version.json" >/dev/null

jq -cn \
  --arg result "verified" \
  --arg platform "${target_os}/${target_arch}" \
  --arg name "${artifact_name}" \
  --arg sha256 "${artifact_digest}" \
  --arg version "${expected_version}" \
  --arg commit "${source_commit}" \
  '{result: $result, platform: $platform, asset: $name, sha256: $sha256,
    version: $version, commit: $commit, components_enabled: false}'
