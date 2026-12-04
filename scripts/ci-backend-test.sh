#!/usr/bin/env bash
# scripts/ci-backend-test.sh — Jenkins 'Backend / Test': vet, the full test suite and the content drift check.
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/kit-env.sh"
export PATH="$(bash scripts/ensure-go.sh):$PATH"
cd backend
go vet ./...
go test -timeout 20m ./...
go test -count=1 ./internal/contentpipeline/drift
