#!/usr/bin/env bash
# Preflight: every image the platform needs exists and the cluster can pull it. Light (pulls + a catalog lookup), runs on the
# k3s host with the cluster's own registry credentials. Exit 1 lists every missing or unpullable image.
#   bash scripts/check-images.sh [app-image-tag]     (tag omitted: only third-party and lab images)
set -uo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
TAG="${1:-}"
# "running": use the commit the public site reports
[[ "$TAG" == running ]] && TAG="$(curl -fsS --max-time 15 "https://${PUBLIC_HOST:-sadhaklab.in}/api/version" | python3 -c 'import json,sys;print(json.load(sys.stdin)["data"]["commit"])')"
REGISTRY="${IMAGE_REGISTRY:-ghcr.io/nayanjaiswal1}"
LAB_REGISTRY="${LAB_REGISTRY:-localhost:5000}"
CRICTL="sudo -n k3s crictl"
fail=0
err="$(mktemp)"; trap 'rm -f "$err"' EXIT
bad() { echo "MISSING/UNPULLABLE: $*" >&2; fail=1; }
# ghcr images: check the manifest through the registry API using the cluster's read:packages secret (ghcr-pull). The credential
# goes to curl over stdin, never on a command line (sudo/journald/ps would record it); kubelet does the real pull via imagePullSecrets.
ghcr_ok() { # $1 = ghcr.io/<owner>/<name>:<tag>
  local ref="${1#ghcr.io/}" repo tag cred bt code
  repo="${ref%:*}"; tag="${ref##*:}"
  cred="$(sudo -n kubectl -n mindforge get secret ghcr-pull -o jsonpath='{.data.\.dockerconfigjson}' 2>/dev/null | base64 -d 2>/dev/null \
    | python3 -c 'import json,sys;a=json.load(sys.stdin)["auths"]["ghcr.io"];print("user = \""+a["username"]+":"+a["password"]+"\"")' 2>/dev/null)" || return 1
  [ -n "$cred" ] || return 1
  bt="$(printf '%s\n' "$cred" | curl -fsS -K - "https://ghcr.io/token?service=ghcr.io&scope=repository:$repo:pull" 2>/dev/null \
    | python3 -c 'import json,sys;print(json.load(sys.stdin).get("token",""))' 2>/dev/null)"
  [ -n "$bt" ] || return 1
  code="$(printf 'header = "Authorization: Bearer %s"\n' "$bt" | curl -s -o /dev/null -w '%{http_code}' -K - \
    -H 'Accept: application/vnd.oci.image.index.v1+json,application/vnd.docker.distribution.manifest.v2+json,application/vnd.oci.image.manifest.v1+json' \
    "https://ghcr.io/v2/$repo/manifests/$tag")"
  [ "$code" = 200 ]
}
crpull() { if [[ "$1" == ghcr.io/* ]]; then ghcr_ok "$1"; else $CRICTL pull "$1" >/dev/null 2>&1; fi; }
pull() { if [[ "$1" == ghcr.io/* && -n "$GHCR_CREDS" ]]; then $CRICTL pull --creds "$GHCR_CREDS" "$1"; else $CRICTL pull "$1"; fi >/dev/null 2>&1; }
pull() { crpull "$1" && echo "ok   $1" || bad "$1"; }

# app images built by the deploy workflow
if [[ -n "$TAG" ]]; then for i in backend frontend labproxy; do pull "$REGISTRY/mindforge-$i:$TAG"; done; fi

# third-party images pinned in the chart
{ awk '/^[a-z]/{k=$1} $1=="image:" && k!="image:" {gsub(/["\047]/,"",$2); r[k]=$2} END{for(k in r) print r[k]}' \
    k8s/chart/mindforge/values.yaml k8s/chart/mindforge/values-ideapad.yaml
  grep -rhoE "image: *[\"']?[a-z0-9./_-]+(:[A-Za-z0-9._-]+)?(@sha256:[a-f0-9]+)?" k8s/chart/mindforge/templates/*.yaml | sed -E "s/image: *[\"']?//"
} | grep -vE "\{\{|^$" | sort -u | while read -r ref; do
    $CRICTL inspecti "$ref" >/dev/null 2>&1 && echo "ok   $ref (present)" || { crpull "$ref" && echo "ok   $ref" || echo "MISSING/UNPULLABLE: $ref" | tee -a "$err" >&2; }
  done
[[ -s "$err" ]] && fail=1

# lab sandbox images: one repo per lab-images/<dir> in the local registry, with at least one tag
catalog="$(curl -fsS --max-time 15 "http://$LAB_REGISTRY/v2/_catalog?n=1000" || true)"
for d in lab-images/lab-*/; do
  [[ -d "$d" ]] || { echo "skip lab images (lab-images/ not synced; it lives in lms-content)"; break; }
  n="mindforge/$(basename "$d")"
  tags="$(curl -fsS --max-time 15 "http://$LAB_REGISTRY/v2/$n/tags/list" 2>/dev/null || true)"
  if grep -q '"tags":\[\]\|"tags":null' <<<"$tags" || ! grep -q "\"$n\"" <<<"$catalog"; then bad "lab image $n not in $LAB_REGISTRY"; else echo "ok   lab $n"; fi
done

((fail)) && { echo "image preflight FAILED" >&2; exit 1; }
echo "image preflight passed"
