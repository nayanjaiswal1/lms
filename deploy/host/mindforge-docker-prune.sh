#!/usr/bin/env bash
# Reclaim Docker disk on the k3s host: anonymous volumes, build cache above KEEP, dangling images.
# Named volumes (backup_postgres_data, ollama, mindforge-registry-data, ...) are never removed:
# `docker volume prune` without -a only touches anonymous volumes. Output goes to the journal.
#   --if-above PCT   do nothing unless / is more than PCT% used (the disk-triggered timer)
# Never add `image prune -a`: it removes lab images, and the next build re-verifies their labs. The routine run keeps the
# same build cache as scripts/prune-host.sh for that reason; only real disk pressure (--if-above) trims it further.
set -euo pipefail
KEEP=30GB
used() { df --output=pcent / | tail -1 | tr -dc '0-9'; }
if [[ "${1:-}" == --if-above ]]; then
  [[ "${2:-}" =~ ^[0-9]+$ ]] || { echo "usage: $0 [--if-above PCT]" >&2; exit 2; }
  (( $(used) > $2 )) || exit 0
  KEEP=10GB
fi
exec 9>/run/mindforge-docker-prune.lock
flock -n 9 || { echo "another prune is running"; exit 0; }
KEEP="${PRUNE_BUILD_CACHE_KEEP:-$KEEP}"
echo "docker prune: / is $(used)% used"
docker volume prune -f
docker builder prune -f --keep-storage "$KEEP"
docker image prune -f
echo "docker prune: / is now $(used)% used"
