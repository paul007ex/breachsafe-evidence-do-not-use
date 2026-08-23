#!/usr/bin/env bash
# SPDX-FileCopyrightText: BreachSAFE
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

set -euo pipefail

usage() {
  printf '%s\n' \
    'usage: build/assemble-container-context.sh ARCH RELEASE_DIR CORE_ASSET_DIR BUILD_VERSION BUILD_COMMIT OUTPUT_CONTEXT' >&2
  exit 2
}

fail() {
  printf 'container context: %s\n' "$1" >&2
  exit 2
}

sha256_file() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum -- "$1" | awk '{print $1}'
    return
  fi
  if command -v shasum >/dev/null 2>&1; then
    shasum -a 256 -- "$1" | awk '{print $1}'
    return
  fi
  fail 'sha256sum or shasum is required'
}

file_size() {
  wc -c <"$1" | tr -d '[:space:]'
}

require_plain_file() {
  local path="$1"
  local label="$2"
  [[ -f "$path" && ! -L "$path" ]] || fail "$label must be a regular non-symlink file"
}

verify_locked_file() {
  local path="$1"
  local label="$2"
  local expected_size="$3"
  local expected_sha256="$4"

  require_plain_file "$path" "$label"
  [[ "$(file_size "$path")" == "$expected_size" ]] || fail "$label size does not match the lock"
  [[ "$(sha256_file "$path")" == "$expected_sha256" ]] || fail "$label SHA-256 does not match the lock"
}

[[ "$#" -eq 6 ]] || usage

arch="$1"
release_dir="$2"
core_asset_dir="$3"
build_version="$4"
build_commit="$5"
output_context="$6"

case "$arch" in
  amd64 | arm64) ;;
  *) fail 'ARCH must be amd64 or arm64' ;;
esac

for path in "$release_dir" "$core_asset_dir" "$output_context"; do
  [[ "$path" == /* && "$path" != *$'\n'* ]] || fail 'directory arguments must be absolute single-line paths'
done
[[ -d "$release_dir" && ! -L "$release_dir" ]] || fail 'RELEASE_DIR must be a non-symlink directory'
[[ -d "$core_asset_dir" && ! -L "$core_asset_dir" ]] || fail 'CORE_ASSET_DIR must be a non-symlink directory'
[[ "$output_context" != / && ! -e "$output_context" && ! -L "$output_context" ]] ||
  fail 'OUTPUT_CONTEXT must be an absent non-root path'
output_parent="$(dirname -- "$output_context")"
[[ -d "$output_parent" && ! -L "$output_parent" ]] || fail 'OUTPUT_CONTEXT parent must be a non-symlink directory'
[[ "$build_version" =~ ^[0-9A-Za-z][0-9A-Za-z.+-]{0,63}$ ]] || fail 'BUILD_VERSION is invalid'
[[ "$build_commit" =~ ^[0-9a-f]{40}$ ]] || fail 'BUILD_COMMIT must be a full lowercase Git commit'

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)"
repository_root="$(cd -- "$script_dir/.." && pwd -P)"
lock_path="$script_dir/epack-core.lock.json"
repository_commit="$(git -C "$repository_root" rev-parse --verify HEAD 2>/dev/null)" ||
  fail 'repository source identity is unavailable'
[[ "$repository_commit" == "$build_commit" ]] || fail 'repository HEAD does not match BUILD_COMMIT'
git -C "$repository_root" diff --quiet --exit-code "$build_commit" -- ||
  fail 'tracked repository files differ from BUILD_COMMIT'

coordinator_name="breachsafe-evidence-linux-$arch"
coordinator_path="$release_dir/$coordinator_name"
coordinator_checksums="$release_dir/checksums.txt"
require_plain_file "$coordinator_path" 'coordinator release binary'
require_plain_file "$coordinator_checksums" 'coordinator checksums'

coordinator_digest_count="$(awk -v name="$coordinator_name" '$2 == name {count++} END {print count + 0}' "$coordinator_checksums")"
[[ "$coordinator_digest_count" -eq 1 ]] || fail 'coordinator checksum entry must appear exactly once'
coordinator_digest="$(awk -v name="$coordinator_name" '$2 == name {print $1}' "$coordinator_checksums")"
[[ "$coordinator_digest" =~ ^[0-9a-f]{64}$ ]] || fail 'coordinator checksum entry is malformed'
[[ "$(sha256_file "$coordinator_path")" == "$coordinator_digest" ]] || fail 'coordinator checksum mismatch'

toolchain="$(awk '$1 == "toolchain" {print $2}' "$repository_root/go.mod")"
[[ "$toolchain" =~ ^go1\.26\.[0-9]+$ ]] || fail 'repository toolchain baseline is invalid'
coordinator_metadata="$(go version -m "$coordinator_path")"
[[ "${coordinator_metadata%%$'\n'*}" == *": $toolchain" ]] || fail 'coordinator toolchain does not match go.mod'
grep -Fqx $'\tpath\tgithub.com/paul007ex/breachsafe-evidence/cmd/breachsafe-evidence' <<<"$coordinator_metadata" ||
  fail 'coordinator module identity is invalid'
LC_ALL=C strings "$coordinator_path" | grep -Fx "$build_version" >/dev/null || fail 'coordinator build version is absent'
LC_ALL=C strings "$coordinator_path" | grep -Fx "$build_commit" >/dev/null || fail 'coordinator build commit is absent'

core_row="$({
  jq -er --arg arch "$arch" '
    [.artifacts[] | select(.goos == "linux" and .goarch == $arch)] |
    if length == 1 then
      .[0] | [.name, (.size | tostring), .sha256, .provenance_name,
        (.provenance_size | tostring), .provenance_sha256] | @tsv
    else
      error("locked core platform must appear exactly once")
    end
  ' "$lock_path"
} 2>/dev/null)" || fail 'cannot resolve the locked core platform'
IFS=$'\t' read -r core_name core_size core_sha256 provenance_name provenance_size provenance_sha256 <<<"$core_row"

checksums_row="$(jq -er '[.release.checksums.name, (.release.checksums.size | tostring), .release.checksums.sha256] | @tsv' "$lock_path")"
IFS=$'\t' read -r checksums_name checksums_size checksums_sha256 <<<"$checksums_row"
verify_locked_file "$core_asset_dir/$checksums_name" 'official core checksums' "$checksums_size" "$checksums_sha256"
verify_locked_file "$core_asset_dir/$core_name" 'official core binary' "$core_size" "$core_sha256"
verify_locked_file "$core_asset_dir/$provenance_name" 'official core provenance' "$provenance_size" "$provenance_sha256"

core_checksum_count="$(awk -v name="$core_name" '$2 == name {count++} END {print count + 0}' "$core_asset_dir/$checksums_name")"
core_checksum_digest="$(awk -v name="$core_name" '$2 == name {print $1}' "$core_asset_dir/$checksums_name")"
[[ "$core_checksum_count" -eq 1 && "$core_checksum_digest" == "$core_sha256" ]] ||
  fail 'official checksum list does not bind the selected core'

for license_name in LICENSE NOTICE; do
  license_row="$(jq -er --arg name "$license_name" '
    [.licenses[] | select(.name == $name)] |
    if length == 1 then .[0] | [(.size | tostring), .sha256] | @tsv
    else error("locked attribution file must appear exactly once") end
  ' "$lock_path")"
  IFS=$'\t' read -r license_size license_sha256 <<<"$license_row"
  verify_locked_file "$core_asset_dir/$license_name" "official core $license_name" "$license_size" "$license_sha256"
done

context_created=false
cleanup() {
  if [[ "$context_created" == true ]]; then
    rm -rf -- "$output_context"
  fi
}
trap cleanup EXIT

install -d -m 0755 "$output_context"
context_created=true
install -d -m 0755 "$output_context/licenses/breachsafe" "$output_context/licenses/epack"
install -d -m 0700 "$output_context/output"
install -m 0555 "$coordinator_path" "$output_context/breachsafe-evidence"
install -m 0555 "$core_asset_dir/$core_name" "$output_context/epack-core"
install -m 0444 "$repository_root/LICENSE" "$output_context/licenses/breachsafe/LICENSE"
install -m 0444 "$repository_root/NOTICE" "$output_context/licenses/breachsafe/NOTICE"
install -m 0444 "$core_asset_dir/LICENSE" "$output_context/licenses/epack/LICENSE"
install -m 0444 "$core_asset_dir/NOTICE" "$output_context/licenses/epack/NOTICE"

[[ "$(find "$output_context" -type f | wc -l | tr -d '[:space:]')" == 6 ]] || fail 'assembled context file count is not exact'
[[ -z "$(find "$output_context" -type l -print)" ]] || fail 'assembled context contains a symlink'
[[ -z "$(find "$output_context/output" -mindepth 1 -print)" ]] || fail 'assembled output seed is not empty'

context_created=false
trap - EXIT
printf 'assembled %s context: coordinator=%s epack-core=%s\n' "$arch" "$coordinator_digest" "$core_sha256"
