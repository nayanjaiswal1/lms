# shellcheck shell=bash
# ensure_local_images <tag>: re-import any app image k3s no longer has. Over its image GC
# threshold the kubelet deletes images no pod uses yet, including one imported earlier in the same
# build (Jenkins 271: frontend ErrImagePull). docker still has it.
ensure_local_images() {
  local img have
  have="$(sudo k3s ctr images ls -q)"
  for img in mindforge-backend mindforge-labproxy mindforge-frontend; do
    grep -qxF "docker.io/library/${img}:$1" <<<"$have" && continue
    echo "k3s no longer has ${img}:$1; importing it again"
    docker save "${img}:$1" | sudo k3s ctr images import -
  done
}
