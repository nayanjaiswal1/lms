#!/usr/bin/env bash
# Push every image a pod uses to the local registry (localhost:5000), so containerd can re-pull it locally
# after the kubelet garbage-collects it. containerd mirrors docker.io/quay.io/ghcr.io/registry.k8s.io to the
# registry first (k3s/registries.yaml), so a GC'd image never needs a public registry (MinIO no longer has one).
# Path in the registry = the image path without its host; docker.io short names get "library/".
# Needs root (k3s ctr), docker and kubectl access. Idempotent: images already in the registry are skipped.
set -euo pipefail
REG="${LOCAL_REGISTRY:-localhost:5000}"
export KUBECONFIG="${KUBECONFIG:-/etc/rancher/k3s/k3s.yaml}"
CTR=(k3s ctr -n k8s.io)
rc=0
mapfile -t refs < <(kubectl get pods -A -o jsonpath='{range .items[*]}{range .spec.containers[*]}{.image}{"\n"}{end}{range .spec.initContainers[*]}{.image}{"\n"}{end}{end}' | sort -u)
for ref in "${refs[@]}"; do
  [[ -n "$ref" && "$ref" != "$REG"/* ]] || continue
  [[ "$ref" != *@* ]] || continue   # digest-pinned refs are mirrored by scripts/ensure-infra-images.sh
  name="$ref"; tag=latest; [[ "${name##*/}" == *:* ]] && { tag="${name##*:}"; name="${name%:*}"; }
  host=docker.io; path="$name"
  if [[ "$name" == */* && "${name%%/*}" == *[.:]* ]]; then host="${name%%/*}"; path="${name#*/}"; fi
  [[ "$host" != docker.io || "$path" == */* ]] || path="library/$path"
  dst="$REG/$path:$tag"
  if curl -fsI -m 10 -H 'Accept: application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.docker.distribution.manifest.v2+json, application/vnd.oci.image.manifest.v1+json' "http://$REG/v2/$path/manifests/$tag" >/dev/null; then continue; fi
  # an image only a finished pod still names may be gone from containerd already: nothing to mirror
  "${CTR[@]}" images ls -q "name==$host/$path:$tag" 2>/dev/null | grep -q . || { echo "skip $ref: not in containerd"; continue; }
  # containerd holds only this node's platform blobs, so `ctr push` of a multi-arch index fails: go through docker.
  had=false; docker image inspect "$host/$path:$tag" >/dev/null 2>&1 && had=true
  # some indexes (attestation manifests) cannot be exported from containerd: pull those from upstream while it still has them
  if { "${CTR[@]}" images export --platform linux/amd64 - "$host/$path:$tag" 2>/dev/null | docker load >/dev/null \
       || docker pull -q "$ref" >/dev/null; } \
     && docker tag "$(docker image inspect -f '{{.Id}}' "${name}:${tag}")" "$dst" && docker push -q "$dst" >/dev/null; then
    echo "mirrored $ref -> $dst"
  else
    echo "FAILED to mirror $ref (not in containerd or push error)" >&2; rc=1
  fi
  docker rmi "$dst" >/dev/null 2>&1 || true
  $had || docker rmi "${name}:${tag}" >/dev/null 2>&1 || true
done
exit "$rc"
