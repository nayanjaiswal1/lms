#!/usr/bin/env bash
# Pull-based deploy: when GitHub's latest release differs from what is running, and the `deploy` workflow has pushed that
# release's images, deploy it with scripts/deploy-ideapad.sh. Outbound HTTPS only: no SSH, tunnel, runner or deploy key.
set -euo pipefail
repo=nayanjaiswal1/lms
dir="${DEPLOY_DIR:-$HOME/mindforge-deploy}"
exec 9>"$dir.lock"; flock -n 9 || exit 0 # one deploy at a time
api() { curl -fsS --max-time 20 "https://api.github.com/repos/$repo/$1"; }
tag=$(api releases/latest | python3 -c 'import json,sys;print(json.load(sys.stdin)["tag_name"])')
running=$(curl -fsS --max-time 20 "https://${PUBLIC_HOST:-sadhaklab.in}/api/version" | python3 -c 'import json,sys;print(json.load(sys.stdin)["data"]["version"])' || true)
[[ "$tag" != "$running" ]] || exit 0
sha=$(api "commits/$tag" | python3 -c 'import json,sys;print(json.load(sys.stdin)["sha"])')
# the build job must have succeeded for this commit (images are in ghcr); otherwise try again next tick
api "actions/workflows/deploy.yml/runs?head_sha=$sha&status=success" | python3 -c 'import json,sys;sys.exit(0 if json.load(sys.stdin)["total_count"] else 1)' \
  || { echo "release $tag: images not built yet"; exit 0; }
[[ -d "$dir/.git" ]] || git clone -q "https://github.com/$repo.git" "$dir"
git -C "$dir" fetch -q --tags --force && git -C "$dir" checkout -q -f "$tag"
cd "$dir"
# images must be pullable by k3s (ghcr credential valid); otherwise skip without a backup or any change, retry next tick
bash scripts/check-images.sh "${sha:0:8}" >&2 || { echo "release $tag: images not pullable by k3s (check the ghcr credential in /etc/rancher/k3s/registries.yaml), skipping"; exit 0; }
bash scripts/deploy-ideapad.sh "$tag"
# separate, gated and idempotent step (off unless ~/mindforge-state/content-publish.enabled); its failure never undoes the deploy
bash scripts/content-release.sh || echo "release $tag: content publish failed, retried by mindforge-content-release.timer"
