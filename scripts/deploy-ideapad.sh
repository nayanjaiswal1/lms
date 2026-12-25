#!/usr/bin/env bash
# Deploy the checked-out commit to the ideapad k3s (run on the ideapad by the `deploy` workflow's self-hosted runner,
# or by hand: bash scripts/deploy-ideapad.sh [version]). Light work only: the images are built and pushed to ghcr by the
# workflow's build job. DB backup -> pull images + helm upgrade -> smoke test;
# a failed rollout or smoke test rolls the release back. Secrets: $SECRETS_FILE (default ~/mindforge-secrets/secrets.ideapad.env).
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
VERSION="${1:-$(git describe --tags --always)}"
TAG="$(git rev-parse --short=8 HEAD)"
HOST="${PUBLIC_HOST:-sadhaklab.in}"
SECRETS_FILE="${SECRETS_FILE:-$HOME/mindforge-secrets/secrets.ideapad.env}"
export KUBECONFIG="${KUBECONFIG:-/etc/rancher/k3s/k3s.yaml}"
K="sudo -n env KUBECONFIG=$KUBECONFIG"

STATE_DIR="${STATE_DIR:-$HOME/mindforge-state}"; mkdir -p "$STATE_DIR"
alert() { [[ "$(cat "$STATE_DIR/alerted" 2>/dev/null)" != "$VERSION" ]] || return 0; echo "$VERSION" > "$STATE_DIR/alerted"; NOTIFY_STATUS=FAILED JOB_NAME="deploy $VERSION" DEPLOY_ENV=ideapad KUBECTL="$K kubectl" NOTIFY_DURATION="$SECONDS s" bash scripts/ci-notify.sh || true; }
trap 'rc=$?; [[ $rc -eq 0 ]] || alert' EXIT

echo "== disk guard"; bash scripts/disk-guard.sh
last="$(cat "$STATE_DIR/last-green-sha" 2>/dev/null || true)"
if [[ -n "$last" ]] && git cat-file -e "$last^{commit}" 2>/dev/null; then echo "== migration lint (since $last)"; bash scripts/lint-migrations.sh "$last"; fi

install -m 600 "$SECRETS_FILE" k8s/secrets.ideapad.env
# optional integrations: empty unless the secrets file sets them (deploy-k8s.sh refuses a file that lacks the keys)
for k in LINKEDIN_CLIENT_ID LINKEDIN_CLIENT_SECRET VAPID_PUBLIC_KEY VAPID_PRIVATE_KEY VAPID_SUBJECT; do
  grep -q "^$k=" k8s/secrets.ideapad.env || echo "$k=" >> k8s/secrets.ideapad.env
done

echo "== backup"; $K HOME="$HOME" BACKUP_DIR="$HOME/mindforge-db-backups" bash scripts/backup-db.sh
echo "== image preflight"; bash scripts/check-images.sh "$TAG"  # fails before anything is replaced: no rollback needed
prev="$($K helm -n mindforge history mindforge -o json | python3 -c 'import json,sys;h=[r for r in json.load(sys.stdin) if r["status"]=="deployed"];print(h[-1]["revision"] if h else "")')"
echo "== deploy (rollback target: revision ${prev:-none})"
rollback() { echo "FAILED: rolling back to ${prev:-?}"; [[ -n "$prev" ]] && $K helm -n mindforge rollback mindforge "$prev" --wait --timeout 5m; exit 1; }
$K env IMAGE_TAG="$TAG" IMAGE_REGISTRY="${IMAGE_REGISTRY:-ghcr.io/nayanjaiswal1}" PUBLIC_HOST="$HOST" GIT_COMMIT="$TAG" APP_VERSION="$VERSION" bash scripts/deploy-k8s.sh ideapad || rollback
for d in backend frontend labproxy; do $K kubectl -n mindforge rollout status "deploy/$d" --timeout=5m || rollback; done
echo "== smoke"; KUBECTL="$K kubectl" bash scripts/verify-public.sh "$HOST" || rollback
git rev-parse HEAD > "$STATE_DIR/last-green-sha"
# Scrape targets, alert rules, dashboards, Loki: applied when they changed since the last successful run. A failure is retried
# on the next deploy and never undoes this one.
monitored="$(cat "$STATE_DIR/monitoring-sha" 2>/dev/null || true)"
if [[ -z "$monitored" ]] || ! git diff --quiet "$monitored" HEAD -- k8s/local-cluster-setup/monitoring grafana/dashboards scripts/setup-monitoring.sh; then
  echo "== monitoring"
  if $K bash scripts/setup-monitoring.sh; then git rev-parse HEAD > "$STATE_DIR/monitoring-sha"; else echo "monitoring setup failed; the deploy stands" >&2; fi
fi
echo "deployed $VERSION ($TAG)"
