#!/usr/bin/env bash
# scripts/ensure-infra-images.sh — make the third-party images the chart runs (MinIO, Piston, RustFS) available from the
# local registry, so a deploy never depends on a public pull. Idempotent: an image already in the registry is skipped.
#   minio   built from the tagged source (k8s/images/minio/Dockerfile): MinIO no longer publishes public images
#   piston, rustfs  mirrored by digest, anonymously (a stale registry login would make a public pull fail)
# The refs come from the chart: upstream from values.yaml, the local copy from values-ideapad.yaml (minio.image,
# piston.image, rustfs.image), which must point at ${REGISTRY}/mindforge/...
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "${SCRIPT_DIR}/.."
CHART=k8s/chart/mindforge
REGISTRY="${LOCAL_REGISTRY:-localhost:5000}"

info()  { echo "[INFO]  $*"; }
error() { echo "[ERROR] $*" >&2; exit 1; }

# value_of <file> <block> -> the `image:` under the top-level `block:` key
value_of() {
  awk -v b="$2" '$0 ~ "^"b":" {f=1; next} /^[^ #]/ {f=0} f && $1 == "image:" {print $2; exit}' "$1"
}

in_registry() { # <name> <tag>
  curl -fsI -m 10 -H 'Accept: application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.docker.distribution.manifest.v2+json, application/vnd.oci.image.manifest.v1+json' \
    "http://${REGISTRY}/v2/$1/manifests/$2" >/dev/null 2>&1
}

push() { # <ref>: layers already uploaded are skipped on a retry
  local attempt
  for attempt in 1 2 3; do docker push "$1" && return 0; sleep 3; done
  error "push of $1 failed after 3 attempts"
}

# target_of <component> <upstream> -> the local ref the ideapad values must use, or empty when it is not mirrored
target_of() {
  local t; t="$(value_of "${CHART}/values-ideapad.yaml" "$1")"
  [[ -z "$t" ]] && return 0
  [[ "$t" == "${REGISTRY}/mindforge/$1:"* ]] || error "values-ideapad.yaml $1.image must be ${REGISTRY}/mindforge/$1:<tag>, got ${t}"
  echo "$t"
}

curl -fsS -m 10 "http://${REGISTRY}/v2/" >/dev/null || error "the local registry ${REGISTRY} does not answer."

minio_src="$(value_of "${CHART}/values.yaml" minio)"; minio_dst="$(target_of minio)"
[[ -n "$minio_src" && -n "$minio_dst" ]] || error "minio.image is missing from values.yaml or values-ideapad.yaml."
if in_registry mindforge/minio "${minio_dst##*:}"; then
  info "${minio_dst} is in the registry."
else
  release="${minio_src##*:}"
  info "Building ${minio_dst} from the ${release} source..."
  docker build --build-arg "RELEASE=${release}" -t "$minio_dst" k8s/images/minio
  push "$minio_dst"
fi

cfg="$(mktemp -d)"; trap 'rm -rf "$cfg"' EXIT
for name in piston rustfs; do
  src="$(value_of "${CHART}/values.yaml" "$name")"; dst="$(target_of "$name")"
  [[ "$src" == *@sha256:* && -n "$dst" ]] || error "${name}.image must be a digest ref in values.yaml and a local ref in values-ideapad.yaml."
  [[ "${dst##*:}" == "$(sed -E 's/.*@sha256:(.{12}).*/\1/' <<<"$src")" ]] || error "the ${name} tag in values-ideapad.yaml must be the first 12 hex of the digest in values.yaml."
  if in_registry "mindforge/${name}" "${dst##*:}"; then
    info "${dst} is in the registry."
  else
    info "Mirroring ${src} to ${dst}..."
    DOCKER_CONFIG="$cfg" docker pull "$src"
    docker tag "$src" "$dst"
    push "$dst"
  fi
done
