#!/bin/sh
set -eu

cd "$(dirname "$0")/.."

go test -tags="integration,e2e" -coverpkg=./... -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go tool cover -html=coverage.out -o coverage.html

printf 'Coverage report: %s/coverage.html\n' "$(pwd)"
