#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
export GOTOOLCHAIN=local

expected_version=$(awk '$1 == "go" { print "go" $2; exit }' go.mod)
actual_version=$(go env GOVERSION)
if [[ "$actual_version" != "$expected_version" ]]; then
  printf 'Chronova requires %s. Found %s.\n' "$expected_version" "$actual_version" >&2
  exit 1
fi

unformatted_files=$(gofmt -l .)
if [[ -n "$unformatted_files" ]]; then
  printf 'Run gofmt on these files:\n%s\n' "$unformatted_files" >&2
  exit 1
fi

go mod tidy -diff
go mod verify
go vet ./...
go build ./...
go test ./...
