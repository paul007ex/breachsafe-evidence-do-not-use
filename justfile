# SPDX-FileCopyrightText: BreachSAFE
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

set shell := ["bash", "-euo", "pipefail", "-c"]

default: check

fmt:
    gofmt -w cmd internal build/*.go

check-fmt:
    files="$(gofmt -l cmd internal build/*.go)"; test -z "$files" || { echo "$files"; exit 1; }

build:
    CGO_ENABLED=0 go build -mod=readonly -trimpath -o bin/breachsafe-evidence ./cmd/breachsafe-evidence

vet:
    go vet -mod=readonly ./...

test:
    go test -mod=readonly -count=1 ./...

race:
    go test -mod=readonly -race -count=1 ./...

fuzz:
    go test -mod=readonly ./internal/cli -run '^$' -fuzz '^FuzzExecute$' -fuzztime=10s
    go test -mod=readonly ./internal/epackcli -run '^$' -fuzz '^FuzzDecodeVersionResult$' -fuzztime=10s

verify:
    go mod verify
    test "$(go list -m all | wc -l | tr -d ' ')" -eq 2
    test "$(go list -m all | sed -n '2p')" = "golang.org/x/sys v0.46.0"
    test ! -e go.work
    test ! -d vendor

lint:
    golangci-lint run

vuln:
    govulncheck ./...

secrets:
    gitleaks detect --no-git --redact --exit-code 1

release-dry-run:
    ./build/release-dry-run.sh dist

verify-epack-core assets os arch:
    ./build/verify-epack-core-assets.sh "{{assets}}" "{{os}}" "{{arch}}"

verify-spec-snapshot checkout:
    ./build/verify-evidence-pack-snapshot.sh "{{checkout}}"

check: check-fmt vet test race fuzz verify
