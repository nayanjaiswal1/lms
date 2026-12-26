#!/usr/bin/env bash
# scripts/lib-lab-images.sh — the one list of lab sandbox images, and the one way to get one: lab_image_resolve builds an
# image only when its inputs (Dockerfile + what it COPYs) changed, so every consumer on a host gets the same image id.
# Sourced by the lab CI scripts and deploy-remote-k3s.sh; add a new lab image here only.
# Each entry: "<dockerfile>|<name:tag>|<build context>". The tag matches LABS_IMAGE_PROFILES and the
# course frontmatter. Images that COPY from lab-images/shared/ need the wider lab-images context.
LAB_IMAGE_SPECS=(
  "lab-images/lab-docker/Dockerfile|mindforge/lab-docker:27|lab-images/lab-docker"
  "lab-images/lab-docker/Dockerfile.sysbox|mindforge/lab-docker-sysbox:27|lab-images/lab-docker"
  "lab-images/lab-k8s/Dockerfile|mindforge/lab-k8s:1.31|lab-images/lab-k8s"
  "lab-images/lab-node-web/Dockerfile|mindforge/lab-node-web:22|lab-images"
  "lab-images/lab-python-web/Dockerfile|mindforge/lab-python-web:3.12|lab-images"
  "lab-images/lab-debug/Dockerfile|mindforge/lab-debug:1|lab-images"
  "lab-images/lab-linux/Dockerfile|mindforge/lab-linux:24.04|lab-images"
  "lab-images/lab-iac/Dockerfile|mindforge/lab-iac:1|lab-images"
  "lab-images/lab-obs/Dockerfile|mindforge/lab-obs:1|lab-images"
  "lab-images/lab-cloud/Dockerfile|mindforge/lab-cloud:1|lab-images"
  "lab-images/lab-sec/Dockerfile|mindforge/lab-sec:1|lab-images"
  "lab-images/lab-docker-static/Dockerfile|mindforge/lab-docker-static:1|lab-images"
  "lab-images/lab-ci/Dockerfile|mindforge/lab-ci:1|lab-images"
  "lab-images/lab-sre/Dockerfile|mindforge/lab-sre:1|lab-images"
  "lab-images/lab-netsec/Dockerfile|mindforge/lab-netsec:1|lab-images"
)

# Where lab_image_resolve and push-lab-images.sh remember what was built and served from which inputs. Keep it
# outside the caches scripts/prune-host.sh cleans. Deleting it forces a rebuild, e.g. to pick up a
# newer base image; a rebuilt image gets a new id, so its labs are verified again.
LAB_IMAGE_STATE_DIR="${LAB_IMAGE_STATE_DIR:-$HOME/.cache/mindforge-lab-image-state}"

# lab_image_spec <name:tag>: its LAB_IMAGE_SPECS entry.
lab_image_spec() {
  local spec _ name
  for spec in "${LAB_IMAGE_SPECS[@]}"; do
    IFS='|' read -r _ name _ <<<"$spec"
    if [[ "$name" == "$1" ]]; then
      echo "$spec"
      return 0
    fi
  done
  echo "lab images: $1 is not listed in scripts/lib-lab-images.sh" >&2
  return 1
}

# lab_files_hash <path>...: contents, symlink targets and executable bits (other mode bits follow the checkout's umask).
lab_files_hash() {
  {
    find "$@" -type f -print0 | LC_ALL=C sort -z | xargs -0r sha256sum
    find "$@" -type l -printf '%p -> %l\n' | LC_ALL=C sort
    find "$@" -type f -perm -u+x -printf 'x %p\n' | LC_ALL=C sort
  } | sha256sum | cut -c1-64
}

# lab_image_inputs <name:tag>: hash of what the image is built from: its Dockerfile, the context .dockerignore and every
# COPY/ADD source taken from the context (--from copies come from another stage or image). Run from the repo root.
lab_image_inputs() {
  local spec dockerfile context src path paths
  spec="$(lab_image_spec "$1")" || return 1
  IFS='|' read -r dockerfile _ context <<<"$spec"
  paths=("$dockerfile")
  [[ ! -f "$context/.dockerignore" ]] || paths+=("$context/.dockerignore")
  while read -r src; do paths+=("$context/$src"); done < <(
    awk '($1 == "COPY" || $1 == "ADD") && !/--from=/ { for (i = 2; i < NF; i++) if ($i !~ /^--/) print $i }' "$dockerfile")
  for path in "${paths[@]}"; do
    [[ -e "$path" ]] || { echo "lab images: $1 needs $path, which does not exist (COPY wildcards are not supported)" >&2; return 1; }
  done
  lab_files_hash "${paths[@]}"
}

# lab_image_served_id <registry/name:tag>: the image id (config digest) the registry serves; prints nothing when the tag
# does not exist. A registry that cannot be read is an error, never "nothing served".
lab_image_served_id() {
  local out
  if out="$(docker manifest inspect --insecure "$1" 2>&1)"; then
    python3 -c 'import json,sys; print(json.load(sys.stdin)["config"]["digest"])' <<<"$out" ||
      { echo "lab images: no image id in the manifest of $1" >&2; return 1; }
  elif ! grep -qiE 'no such manifest|manifest unknown|name unknown' <<<"$out"; then
    echo "lab images: cannot read $1 from the registry: $out" >&2
    return 1
  fi
}

# lab_image_state <build|served> <name:tag>: that state file; it holds "<inputs> <image id>".
lab_image_state() {
  local n="${2//\//_}"
  echo "$LAB_IMAGE_STATE_DIR/$1.${n//:/_}"
}

lab_image_remember() { # <build|served> <name:tag> <inputs> <id>
  local f
  f="$(lab_image_state "$1" "$2")"
  mkdir -p "$LAB_IMAGE_STATE_DIR" && printf '%s %s\n' "$3" "$4" >"$f.tmp" && mv "$f.tmp" "$f"
}

# LAB_BUILD_CGROUP (optional): cgroup the build steps run in, so they only get CPU nobody else wants (docs/release.md).
# lab_image_resolve <name:tag>: tags <name:tag> with the image for its current inputs and prints that image's id. The
# recorded build is reused (pulled back from the registry if local docker lost it); only new inputs are built.
lab_image_resolve() {
  local name="$1" inputs state have="" id="" spec dockerfile context ref served
  inputs="$(lab_image_inputs "$name")" || return 1
  state="$(lab_image_state build "$name")"
  [[ ! -f "$state" ]] || read -r have id <"$state"
  if [[ "$have" == "$inputs" ]]; then
    if ! docker image inspect "$id" &>/dev/null; then
      ref="${REGISTRY:-localhost:5000}/$name"
      served="$(lab_image_served_id "$ref")" || served=""
      if [[ "$served" == "$id" ]]; then docker pull -q "$ref" >/dev/null || true; fi
    fi
    if docker image inspect "$id" &>/dev/null; then
      docker tag "$id" "$name" || return 1
      echo "$id"
      return 0
    fi
  fi
  spec="$(lab_image_spec "$name")" || return 1
  IFS='|' read -r dockerfile _ context <<<"$spec"
  echo "lab images: building $name" >&2
  id="$(docker build -q ${LAB_BUILD_CGROUP:+--cgroup-parent "$LAB_BUILD_CGROUP"} -t "$name" -f "$dockerfile" "$context")" || return 1
  lab_image_remember build "$name" "$inputs" "$id" || return 1
  echo "$id"
}

# lab_image_layers <ref>: the image's filesystem identity, the same in every docker image store and after save/load.
lab_image_layers() {
  local layers
  layers="$(docker image inspect -f '{{json .RootFS.Layers}}' "$1")" || return 1
  sha256sum <<<"$layers" | cut -c1-64
}

# The verified-images record (ci-bundle-verify.sh writes it) holds for one lab-images/ tree AND one bundle content tree:
# images verified against other content (e.g. a change that was later reverted) must not be pushed.
# From the files, not from git: they come from the private content repo and are ignored here.
lab_record_header() {
  [[ -d lab-images && -d content/bundles ]] || { echo "lab images: run bash scripts/content-sync.sh first" >&2; return 1; }
  echo "# lab-images $(lab_files_hash lab-images) content $(lab_files_hash content/bundles)"
}
lab_record_current() { [[ -f "$1" && "$(head -n1 "$1")" == "$(lab_record_header)" ]]; }
