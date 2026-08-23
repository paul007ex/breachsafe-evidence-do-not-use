#!/usr/bin/env bash
# SPDX-FileCopyrightText: BreachSAFE
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

set -euo pipefail

if [[ "$#" -ne 1 || -z "$1" ]]; then
  echo "usage: build/release-dry-run.sh OUTPUT_DIRECTORY" >&2
  exit 2
fi

output_dir="$1"
if [[ -e "$output_dir" ]]; then
  echo "refusing to replace existing output: $output_dir" >&2
  exit 2
fi

version="${BUILD_VERSION:-0.0.0-dev}"
commit="${BUILD_COMMIT:-$(git rev-parse --verify HEAD)}"
if [[ ! "$version" =~ ^[0-9A-Za-z][0-9A-Za-z.+-]{0,63}$ ]]; then
  echo "invalid BUILD_VERSION" >&2
  exit 2
fi
if [[ ! "$commit" =~ ^[0-9a-f]{40}$ ]]; then
  echo "BUILD_COMMIT must be a full lowercase Git commit" >&2
  exit 2
fi

mkdir -- "$output_dir"

readonly version_path="github.com/paul007ex/breachsafe-evidence/internal/version"
readonly ldflags="-s -w -X ${version_path}.buildVersion=${version} -X ${version_path}.buildCommit=${commit}"
readonly targets=(darwin/amd64 darwin/arm64 linux/amd64 linux/arm64)

for target in "${targets[@]}"; do
  os="${target%/*}"
  arch="${target#*/}"
  binary="${output_dir}/breachsafe-evidence-${os}-${arch}"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build \
    -mod=readonly \
    -trimpath \
    -buildvcs=false \
    -ldflags "$ldflags" \
    -o "$binary" \
    ./cmd/breachsafe-evidence
  go version -m "$binary" >>"${output_dir}/build-metadata.txt"
done

if command -v sha256sum >/dev/null 2>&1; then
  (
    cd "$output_dir"
    sha256sum breachsafe-evidence-*
  ) >"${output_dir}/checksums.txt"
else
  (
    cd "$output_dir"
    shasum -a 256 breachsafe-evidence-*
  ) >"${output_dir}/checksums.txt"
fi
