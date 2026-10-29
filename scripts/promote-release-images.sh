#!/usr/bin/env bash
# scripts/promote-release-images.sh — Give the images CI already built for a commit a release tag, without
# rebuilding: the image that passed the tests is the image that ships.
#   IMAGE_REGISTRY=ghcr.io/<user> bash scripts/promote-release-images.sh <from-tag> <to-tag>
# e.g. <from-tag> = commit sha, <to-tag> = v1.4.0. Needs docker already logged in to the registry.
set -euo pipefail

FROM="${1:-}"; TO="${2:-}"
[[ -n "${IMAGE_REGISTRY:-}" && -n "$FROM" && -n "$TO" ]] || { echo "usage: IMAGE_REGISTRY=... $0 <from-tag> <to-tag>" >&2; exit 1; }
[[ "$TO" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "release tag must look like v1.2.3, got '$TO'" >&2; exit 1; }

for img in mindforge-backend mindforge-labproxy mindforge-frontend; do
  docker pull "${IMAGE_REGISTRY}/${img}:${FROM}"
  docker tag "${IMAGE_REGISTRY}/${img}:${FROM}" "${IMAGE_REGISTRY}/${img}:${TO}"
  docker push "${IMAGE_REGISTRY}/${img}:${TO}"
done
echo "Tagged ${FROM} -> ${TO}"
