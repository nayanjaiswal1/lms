#!/usr/bin/env bash
# Publish the private course content (lms-content) into the running release's database, as its own step after a healthy rollout.
# Run on the k3s host from the deployed checkout: by deploy/host/mindforge-deploy-poll.sh after a deploy and by the
# mindforge-content-release timer. Gated and idempotent:
#   - off unless $STATE_DIR/content-publish.enabled exists (opt-in, nothing publishes by default)
#   - the deployed backend must be rolled out and /api/version must report this checkout's version
#   - nothing happens when this version + the lms-content head were already published ($STATE_DIR/content-published)
#   - content-publish.sh fails closed without a passing verify result per bundle; a dry run goes first, then `mf drift --db`
# Env: STATE_DIR (~/mindforge-state), LMS_CONTENT_KEY_FILE (~/mindforge-secrets/lms-content.key), LMS_CONTENT_REF (master),
#      PUBLIC_HOST (sadhaklab.in), KUBECTL (sudo -n kubectl), SYNC_CMD / PUBLISH_CMD / DRIFT_CMD (test hooks).
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
STATE_DIR="${STATE_DIR:-$HOME/mindforge-state}"
export LMS_CONTENT_KEY_FILE="${LMS_CONTENT_KEY_FILE:-$HOME/mindforge-secrets/lms-content.key}"
ref="${LMS_CONTENT_REF:-master}"
K="${KUBECTL:-sudo -n kubectl}"
log() { echo "content-release: $*"; }
mkdir -p "$STATE_DIR"

[[ -f "$STATE_DIR/content-publish.enabled" ]] || { log "disabled (touch $STATE_DIR/content-publish.enabled to enable)"; exit 0; }
[[ -f "$LMS_CONTENT_KEY_FILE" ]] || { log "no deploy key at $LMS_CONTENT_KEY_FILE, skipping"; exit 0; }

version="$(git describe --tags --always)"
running="$(curl -fsS --max-time 20 "https://${PUBLIC_HOST:-sadhaklab.in}/api/version" | python3 -c 'import json,sys;print(json.load(sys.stdin)["data"]["version"])' || true)"
[[ "$running" == "$version" ]] || { log "running '$running' is not this checkout '$version', skipping"; exit 0; }
$K -n mindforge rollout status deploy/backend --timeout=60s >/dev/null || { log "backend is not rolled out, skipping"; exit 0; }

head="$(GIT_SSH_COMMAND="ssh -i $LMS_CONTENT_KEY_FILE -o IdentitiesOnly=yes -o UserKnownHostsFile=$PWD/scripts/github_known_hosts" \
  git ls-remote git@github.com:nayanjaiswal1/lms-content.git "refs/heads/$ref" | cut -f1)"
[[ -n "$head" ]] || { log "cannot resolve lms-content@$ref" >&2; exit 1; }
want="$version $head"
[[ "$(cat "$STATE_DIR/content-published" 2>/dev/null || true)" != "$want" ]] || { log "already published ($want)"; exit 0; }

${SYNC_CMD:-bash scripts/content-sync.sh}
export TARGET=k8s KUBECTL="$K"
DRY_RUN=1 ${PUBLISH_CMD:-bash scripts/content-publish.sh}
${PUBLISH_CMD:-bash scripts/content-publish.sh}
${DRIFT_CMD:-$K -n mindforge exec deploy/backend -- /app/mf drift --db}
printf '%s\n' "$want" > "$STATE_DIR/content-published"
log "published $want"
