#!/usr/bin/env bash
# Static checks for the deploy path, run by CI on every PR (and runnable locally). They catch the ways it
# has broken before: the chart or Jenkinsfile deleted/reverted by an unrelated change, scripts pointing at
# files that no longer exist, a values file that stops rendering, kustomize creeping back over the Helm release.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

fail=0
bad() { echo "FAIL: $*" >&2; fail=1; }

for f in Jenkinsfile release-please-config.json .release-please-manifest.json scripts/promote-release-images.sh k8s/chart/mindforge/Chart.yaml k8s/secrets.env.example scripts/deploy-k8s.sh scripts/db-seed-courses.sh backend/db/fixtures/platform-author.sql; do
  [[ -f "$f" ]] || bad "$f is missing"
done

for sh in scripts/*.sh; do bash -n "$sh" || bad "$sh has a syntax error"; done

# Every repo path a script or the Jenkinsfile names must exist (generated and git-ignored files excepted).
while IFS= read -r ref; do
  # scripts/cheats and the lab-block fixture are synced from lms-content (not in this tree)
  case "$ref" in k8s/secrets.*.env|k8s/overlays/*|scripts/cheats/*|backend/db/fixtures/lab-blocks.generated.sql) continue ;; esac
  [[ -e "$ref" ]] || bad "$ref is referenced by a script or the Jenkinsfile but does not exist"
done < <(grep -hoE '(k8s|scripts|backend/db/fixtures)/[A-Za-z0-9_./-]+\.(yaml|yml|sh|py|sql|env\.example)' Jenkinsfile scripts/*.sh | sort -u)

# The cluster is owned by Helm; kustomize applies would fight it.
if grep -nE 'kubectl apply -k|kustomize build' Jenkinsfile scripts/*.sh | grep -v 'check-deploy-config.sh'; then
  bad "kustomize apply found; the chart owns the cluster"
fi

# Behind the proxy req.url is the container's 0.0.0.0:3000, so a redirect built from it strands the browser.
if grep -rnE 'new URL\([^)]*,\s*(req|request)\.url\)' frontend/app frontend/lib frontend/proxy.ts; then
  bad "redirect anchored to req.url; use NEXT_PUBLIC_APP_URL (see frontend/app/auth/callback/route.ts)"
fi

bash scripts/check-alerts.sh || bad "alert rules or Alertmanager config failed promtool/amtool"

command -v helm >/dev/null || { echo "helm not installed; skipped chart rendering" >&2; exit "$fail"; }
for values in k8s/chart/mindforge/values-*.yaml; do
  env="$(basename "$values" .yaml)"; env="${env#values-}"
  args=(-f "$values" --set domain=ci.example.test --set public.host=ci.example.org --set secret.checksum=ci --set image.tag=ci)
  helm lint k8s/chart/mindforge "${args[@]}" >/dev/null || bad "helm lint failed for $env"
  helm template mindforge k8s/chart/mindforge -n mindforge "${args[@]}" >/dev/null || bad "helm template failed for $env"
done
exit "$fail"
