#!/usr/bin/env bash
# Deploy the checked-out commit to the ideapad k3s (run on the ideapad by the `deploy` workflow's self-hosted runner,
# or by hand: bash scripts/deploy-ideapad.sh [version]). DB backup -> build+import images -> helm upgrade -> smoke test;
# a failed rollout or smoke test rolls the release back. Secrets: $SECRETS_FILE (default ~/mindforge-secrets/secrets.ideapad.env).
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
VERSION="${1:-$(git describe --tags --always)}"
TAG="$(git rev-parse --short=8 HEAD)"
HOST="${PUBLIC_HOST:-sadhaklab.in}"
SECRETS_FILE="${SECRETS_FILE:-$HOME/mindforge-secrets/secrets.ideapad.env}"
export KUBECONFIG="${KUBECONFIG:-/etc/rancher/k3s/k3s.yaml}"
K="sudo -n env KUBECONFIG=$KUBECONFIG"

install -m 600 "$SECRETS_FILE" k8s/secrets.ideapad.env
# optional integrations: empty unless the secrets file sets them (deploy-k8s.sh refuses a file that lacks the keys)
for k in LINKEDIN_CLIENT_ID LINKEDIN_CLIENT_SECRET VAPID_PUBLIC_KEY VAPID_PRIVATE_KEY VAPID_SUBJECT; do
  grep -q "^$k=" k8s/secrets.ideapad.env || echo "$k=" >> k8s/secrets.ideapad.env
done

echo "== backup"; $K HOME="$HOME" BACKUP_DIR="$HOME/mindforge-db-backups" bash scripts/backup-db.sh
echo "== build $VERSION ($TAG)"
$K HOME="$HOME" DOMAIN="$HOST" GOOGLE_OAUTH_ENABLED=true IMAGE_TAG="$TAG" APP_VERSION="$VERSION" bash scripts/build-k3s-local-images.sh all
prev="$($K helm -n mindforge history mindforge -o json | python3 -c 'import json,sys;h=[r for r in json.load(sys.stdin) if r["status"]=="deployed"];print(h[-1]["revision"] if h else "")')"
echo "== deploy (rollback target: revision ${prev:-none})"
rollback() { echo "FAILED: rolling back to ${prev:-?}"; [[ -n "$prev" ]] && $K helm -n mindforge rollback mindforge "$prev" --wait --timeout 5m; exit 1; }
$K env IMAGE_TAG="$TAG" LOCAL_IMAGES=1 PUBLIC_HOST="$HOST" GIT_COMMIT="$TAG" APP_VERSION="$VERSION" bash scripts/deploy-k8s.sh ideapad || rollback
for d in backend frontend labproxy; do $K kubectl -n mindforge rollout status "deploy/$d" --timeout=5m || rollback; done
echo "== smoke"; bash scripts/verify-public.sh "$HOST" || rollback
echo "deployed $VERSION ($TAG)"
