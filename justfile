# SPDX-FileCopyrightText: BreachSAFE
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

set shell := ["bash", "-euo", "pipefail", "-c"]

default: check

fmt:
    gofmt -w cmd internal

check-fmt:
    files="$(gofmt -l cmd internal)"; test -z "$files" || { echo "$files"; exit 1; }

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

verify:
    go mod verify
    test "$(go list -m all | wc -l | tr -d ' ')" -eq 1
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

check: check-fmt vet test race fuzz verify
