#!/usr/bin/env bash
# scripts/deploy-by-hand.sh [public-host] — build the checked-out commit on the ideapad and deploy it there
# (docs/release.md, "Deploy by hand"). Run on the ideapad, from a clean checkout of the commit to ship:
#   git fetch origin && git checkout origin/master && bash scripts/deploy-by-hand.sh
# Needs k8s/secrets.ideapad.env and the synced course content in the checkout (both git-ignored). A failed helm upgrade rolls itself back; a failed smoke
# test does not, so the script says how to. It verifies and publishes no labs or course content.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
HOST="${1:-sadhaklab.in}"

changes="$(git status --porcelain)"
[[ -z "$changes" ]] || { printf 'refusing to deploy a dirty checkout (images are tagged with the commit):\n%s\n' "$changes" >&2; exit 1; }
[[ -f k8s/secrets.ideapad.env ]] || { echo "k8s/secrets.ideapad.env is missing: copy it into this checkout first" >&2; exit 1; }
[[ -f backend/db/fixtures/lab-blocks.generated.sql ]] || { echo "the backend image embeds the lab blocks: run bash scripts/content-sync.sh first" >&2; exit 1; }

KUBECONFIG="$HOME/.kube/config"
IMAGE_TAG="$(git rev-parse --short=8 HEAD)"
export KUBECONFIG IMAGE_TAG DOMAIN="$HOST" GOOGLE_OAUTH_ENABLED=true

bash scripts/disk-guard.sh
bash scripts/backup-db.sh
bash scripts/ensure-infra-images.sh
bash scripts/build-k3s-local-images.sh all
# The same images on a throwaway copy first (docs/staging.md). SKIP_STAGING=1 is for an urgent fix or a full machine.
if [[ "${SKIP_STAGING:-}" != 1 ]]; then
  bash scripts/staging.sh check || { echo "the release failed on staging; the live site was not touched" >&2; exit 1; }
fi
bash scripts/cpu-room.sh 600
LOCAL_IMAGES=1 PUBLIC_HOST="$HOST" DOMAIN='' GIT_COMMIT="$(git rev-parse HEAD)" bash scripts/deploy-k8s.sh ideapad
bash scripts/verify-public.sh "$HOST" || { echo "smoke test failed; the new version is live. Roll back: helm rollback mindforge -n mindforge" >&2; exit 1; }
bash scripts/setup-monitoring.sh || echo "monitoring setup failed; the deploy stands. Run it again: bash scripts/setup-monitoring.sh" >&2
echo "deployed $IMAGE_TAG to https://$HOST"
