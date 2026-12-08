#!/usr/bin/env bash
# scripts/checker-id.sh — prints the id of the lab verifier's own source: a hash of every source file in the package
# closure of internal/contentpipeline/verify that can change a lab verdict (verify, labs, labkinds, labbuild,
# labauthor, labblock), the recipe-verify driver in cmd/coursegen, and the version of every module those packages compile
# (not all of go.mod/go.sum: a dependency bump the verifier does not import keeps the cache). `mf verify --checker-id` and
# `coursegen blocks verify --checker-id` put it in their cache keys, so a changed checker never reuses an old pass and
# nobody has to bump a version by hand. --list prints the hashed files instead.
# Needs Go on PATH (scripts/ensure-go.sh). The same checkout gives the same id on every machine (.gitattributes: LF).
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/../backend"

# Lab sandboxes and the CI host are Linux, so pick the Linux file set wherever this runs.
list="$(GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go list -deps \
  -f '{{$p := .ImportPath}}{{range .GoFiles}}{{$p}}/{{.}}{{"\n"}}{{end}}{{range .EmbedFiles}}{{$p}}/{{.}}{{"\n"}}{{end}}' \
  ./internal/contentpipeline/verify)"
files="$(tr -d '\r' <<<"$list" | sed -n 's#^github\.com/mindforge/backend/##p' |
  grep -E '^internal/(contentpipeline/verify|labs|labkinds|labbuild|labauthor|labblock)/' | LC_ALL=C sort)" ||
  { echo "checker-id: no verifier sources found" >&2; exit 1; }
mapfile -t sources <<<"$files"
# blocks.go resolves a recipe, blocks_verify.go runs it and decides what passed; blocks_import.go judges nothing.
sources+=(cmd/coursegen/blocks.go cmd/coursegen/blocks_verify.go)
if [[ "${1:-}" == --list ]]; then
  printf '%s\n' "${sources[@]}"
  exit 0
fi
sums="$(sha256sum "${sources[@]}")"
# The go directive (language semantics) plus each non-main module the closure builds from, with any replace target.
mods="$(
  go list -m -f 'go {{.GoVersion}}'
  GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go list -deps -f \
    '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}{{with .Replace}} => {{.Path}} {{.Version}}{{end}}{{end}}{{end}}' \
    ./internal/contentpipeline/verify ./cmd/coursegen | sed '/^$/d' | LC_ALL=C sort -u
)"
printf '%s\n%s\n' "${sums// \*/  }" "$(tr -d '\r' <<<"$mods")" | sha256sum | cut -c1-16
