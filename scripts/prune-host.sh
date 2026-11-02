#!/usr/bin/env bash
# Free disk on the k3s/Jenkins box: unused Docker images/containers, size-capped build cache, anonymous volumes,
# stale CI/tool caches, old Jenkins workspace copies and journal logs. Named Docker volumes (registry, databases) are never touched.
# Above ~85% disk the kubelet GCs imported-but-not-yet-running images, which broke a deploy (frontend ErrImagePull).
# Safe to run from cron: running containers and k3s's own containerd images are untouched, and it does nothing while a build runs.
#   --apply   actually delete (default: print what would be reclaimed)
# Cron (daily 04:10): 10 4 * * * bash $HOME/mindforge/scripts/prune-host.sh --apply >> $HOME/.cache/mindforge-prune.log 2>&1
set -euo pipefail
IMAGE_AGE="${PRUNE_IMAGE_AGE:-72h}"      # keep recent images so the next build still hits its layer cache
CACHE_KEEP="${PRUNE_CACHE_KEEP:-15GB}"   # build cache is capped by size: recent layers survive, the 60G pile-up does not
TOOL_CACHE_DAYS="${PRUNE_TOOL_CACHE_DAYS:-14}"
WORKSPACE_DAYS="${PRUNE_WORKSPACE_DAYS:-7}"
JOURNAL_MAX="${PRUNE_JOURNAL_MAX:-200M}"

exec 9>/tmp/mindforge-prune.lock
flock -n 9 || { echo "another prune is running"; exit 0; }
if pgrep -f "docker (buildx )?build" >/dev/null; then echo "a docker build is running; skipping"; exit 0; fi

echo "== $(date -Is) disk before: $(df --output=pcent / | tail -1 | tr -d ' ')"
if [[ "${1:-}" != --apply ]]; then docker system df; echo "dry run: pass --apply to delete"; exit 0; fi

docker container prune -f --filter "until=${IMAGE_AGE}"
docker image prune -af --filter "until=${IMAGE_AGE}"
docker builder prune -f --keep-storage "$CACHE_KEEP"
docker volume prune -f   # anonymous volumes only; named volumes (data) are kept

# files in tool caches (go build, pip, bun, npm; mine, Jenkins' and the GitHub runner's) not touched for N days
for d in "$HOME/.cache/go-build" "$HOME/.cache/pip" "$HOME/.npm/_cacache" /var/lib/jenkins/.cache /home/gh-runner/.cache; do
  [[ -d "$d" ]] && { find "$d" -type f -mtime "+$TOOL_CACHE_DAYS" -delete 2>/dev/null || sudo -n find "$d" -type f -mtime "+$TOOL_CACHE_DAYS" -delete 2>/dev/null || true; }
done
# parallel-build workspace copies (mindforge@2, @3...) idle for N days; the main workspace is never matched
sudo -n find /var/lib/jenkins/workspace -maxdepth 1 -name '*@*' -not -name '*@tmp' -mtime "+$WORKSPACE_DAYS" -exec rm -rf {} + 2>/dev/null || true
sudo -n journalctl --vacuum-size="$JOURNAL_MAX" 2>/dev/null || echo "journal vacuum skipped (needs passwordless sudo)"
echo "== disk after: $(df --output=pcent / | tail -1 | tr -d ' ')"
