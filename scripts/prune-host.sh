#!/usr/bin/env bash
# Free disk on the k3s/Jenkins box: unused Docker images/containers, size-capped build cache, anonymous volumes,
# stale CI/tool caches, old Jenkins workspace copies and journal logs. Named Docker volumes (registry, databases) are never touched.
# Above ~85% disk the kubelet GCs imported-but-not-yet-running images, which broke a deploy (frontend ErrImagePull).
# Safe to run from cron: running containers and k3s's own containerd images are untouched, and it does nothing while a build runs.
# Never removed: lab sandbox images, bundle/lab verify caches and the ensure-go toolchain. Losing any of them makes the
# next build re-verify labs (hours), and a toolchain keeps its tarball mtimes, so an age purge guts a fresh one.
#   --apply   actually delete (default: list the images and cache files that would be deleted)
# Cron runs an installed copy as root, hourly (it must reach every runner's cache; CI fills 30G+ a day), so reinstall
# after editing: sudo install -m 0755 scripts/prune-host.sh /usr/local/bin/mindforge-prune-host.sh
#   17 * * * * /usr/local/bin/mindforge-prune-host.sh --apply >> /var/log/mindforge-prune.log 2>&1
# Check: bash scripts/prune-host.test.sh
set -euo pipefail
IMAGE_AGE="${PRUNE_IMAGE_AGE:-72h}"      # keep recent images so the next build still hits its layer cache
# build cache is capped by size: recent layers survive, the 60G pile-up does not. An evicted lab image layer rebuilds under
# a new image id (re-verify), so the cap leaves room for the lab layers beside the app builds.
CACHE_KEEP="${PRUNE_CACHE_KEEP:-30GB}"
TOOL_CACHE_DAYS="${PRUNE_TOOL_CACHE_DAYS:-14}"
WORKSPACE_DAYS="${PRUNE_WORKSPACE_DAYS:-7}"
JOURNAL_MAX="${PRUNE_JOURNAL_MAX:-200M}"
# tool caches (go build, pip, bun, npm; mine, Jenkins' and the GitHub runner's), space-separated
CACHE_DIRS="${PRUNE_CACHE_DIRS:-$HOME/.cache/go-build $HOME/.cache/pip $HOME/.npm/_cacache /var/lib/jenkins/.cache /home/jenkins-agent/.cache /home/gh-runner/.cache}"
# Go marks a cache entry each time a build uses it (mtime), so busy CI never ages entries past TOOL_CACHE_DAYS, and many
# branches fill it with fresh entries faster than any age rule frees: cap by size, evicting least recently used first.
GO_CACHE_MAX_GB="${PRUNE_GO_CACHE_MAX_GB:-15}"
# unquoted on use, so the globs expand: every user's cache, plus Jenkins' on the k3s box (its home is /var/lib/jenkins)
GO_CACHES="${PRUNE_GO_CACHES:-/root/.cache/go-build /home/*/.cache/go-build /var/lib/jenkins/.cache/go-build}"
WORKSPACE_ROOTS="${PRUNE_WORKSPACE_ROOTS:-/var/lib/jenkins/workspace /home/jenkins-agent/jenkins/workspace}"
# cron has no WSL interop env, so Docker Desktop's CLI may be missing or unreachable: skip the docker steps then, prune the rest
have_docker() { command -v docker >/dev/null && docker info >/dev/null 2>&1; }
KEEP_DIRS=(-name mindforge-go -o -name mindforge-bundle-verify -o -name 'mindforge-lab-verify*')
KEEP_IMAGES='(^|/)mindforge/lab-'
[[ "$IMAGE_AGE" =~ ^[0-9]+h$ ]] || { echo "PRUNE_IMAGE_AGE must be whole hours, like 72h" >&2; exit 2; }

exec 9>"${PRUNE_LOCK:-/tmp/mindforge-prune.lock}"
flock -n 9 || { echo "another prune is running"; exit 0; }
if pgrep -f "docker (buildx )?build" >/dev/null; then echo "a docker build is running; skipping"; exit 0; fi

# tagged images older than IMAGE_AGE, lab images excepted (`docker image prune -a` cannot exclude by name)
stale_images() {
  local cutoff ref created
  cutoff=$(( $(date +%s) - ${IMAGE_AGE%h} * 3600 ))
  docker images --format '{{.Repository}}:{{.Tag}}|{{.CreatedAt}}' | while IFS='|' read -r ref created; do
    [[ "$ref" == *'<none>'* || "$ref" =~ $KEEP_IMAGES ]] && continue
    if (( $(date -d "${created% *}" +%s) < cutoff )); then echo "$ref"; fi
  done
}

# trim_go_cache <dir>: keep the most recently used entries up to GO_CACHE_MAX_GB, delete the rest (LRU). A running
# build only touches fresh entries, which sort first and are kept.
trim_go_cache() {
  find "$1" -type f -printf '%T@ %s %p
' 2>/dev/null | sort -rn |
    awk -v cap="$(( GO_CACHE_MAX_GB * 1024 * 1024 * 1024 ))" '{ t += $2; if (t > cap) { sub(/^[^ ]+ [^ ]+ /, ""); printf "%s%c", $0, 0 } }' |
    xargs -0r rm -f -- || true
}

# prune_files <dir> list|delete: files not touched for TOOL_CACHE_DAYS, never entering KEEP_DIRS.
# (xargs, not -delete: -delete implies -depth, which silently disables -prune.)
prune_files() {
  local as=()
  if [[ ! -O "$1" ]] && sudo -n true 2>/dev/null; then as=(sudo -n); fi
  { "${as[@]}" find "$1" -type d \( "${KEEP_DIRS[@]}" \) -prune -o -type f -mtime "+$TOOL_CACHE_DAYS" -print0 2>/dev/null || true; } |
    if [[ "$2" == delete ]]; then "${as[@]}" xargs -0r rm -f -- || true; else tr '\0' '\n' | sed 's/^/would delete file /'; fi
}

echo "== $(date -Is) disk before: $(df --output=pcent / | tail -1 | tr -d ' ')"
if [[ "${1:-}" != --apply ]]; then
  if have_docker; then docker system df; stale_images | sed 's/^/would remove image /'; else echo "docker unreachable: docker steps skipped"; fi
  for d in $CACHE_DIRS; do if [[ -d "$d" ]]; then prune_files "$d" list; fi; done
  for d in $GO_CACHES; do if [[ -d "$d" ]]; then echo "go cache $d: $(du -sh "$d" | cut -f1) (cap ${GO_CACHE_MAX_GB}G)"; fi; done
  echo "dry run: pass --apply to delete"
  exit 0
fi

if have_docker; then
  docker container prune -f --filter "until=${IMAGE_AGE}"
  # an image a container still uses is refused by rmi and stays
  stale_images | while read -r ref; do docker rmi "$ref" || true; done
  docker image prune -f --filter "until=${IMAGE_AGE}"   # dangling only
  docker builder prune -f --max-used-space "$CACHE_KEEP"
  docker volume prune -f   # anonymous volumes only; named volumes (data) are kept
else
  echo "docker unreachable: docker steps skipped"
fi

for d in $CACHE_DIRS; do if [[ -d "$d" ]]; then prune_files "$d" delete; fi; done
for d in $GO_CACHES; do
  [[ -d "$d" ]] || continue
  if (( $(du -s --block-size=1G "$d" | cut -f1) > GO_CACHE_MAX_GB )); then
    trim_go_cache "$d"
    echo "go cache $d over ${GO_CACHE_MAX_GB}G: trimmed to $(du -sh "$d" | cut -f1)"
  fi
done
# parallel-build workspace copies (mindforge@2, @3...) idle for N days; the main workspace is never matched
for w in $WORKSPACE_ROOTS; do
  sudo -n find "$w" -maxdepth 1 -name '*@*' -not -name '*@tmp' -mtime "+$WORKSPACE_DAYS" -exec rm -rf {} + 2>/dev/null || true
done
# work dirs a killed go build left behind (an interrupted whole-program deadcode leaves GBs); live builds are minutes old
find /tmp -maxdepth 1 -name "go-build*" -mmin +360 -exec rm -rf {} + 2>/dev/null || true
fstrim / 2>/dev/null || true   # hand freed blocks back so the sparse VHDX on Windows shrinks too
sudo -n journalctl --vacuum-size="$JOURNAL_MAX" 2>/dev/null || echo "journal vacuum skipped (needs passwordless sudo)"
echo "== disk after: $(df --output=pcent / | tail -1 | tr -d ' ')"
