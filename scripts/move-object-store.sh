#!/usr/bin/env bash
# scripts/move-object-store.sh <stage|ideapad> <step> — move the uploaded files from MinIO to RustFS while the site stays
# up, and give the app a key that opens only its own buckets. Guide: docs/object-storage.md.
#   switch-help    print the whole procedure for this environment
#   copy           copy every bucket from MinIO to RustFS; run it as often as needed, it skips what is already there.
#                  Before the switch RustFS is made an exact mirror; after it, only files RustFS lacks are added
#   verify         compare both stores: number of objects, sizes, and type and SHA-256 of every object
#   copy-back      for going back: add the files only RustFS has to MinIO, then compare. Overwrites and removes nothing
#   app-key        create a limited key in RustFS and write it to k8s/secrets.<env>.env (next deploy applies it)
#   drop-old-keys  after that deploy: delete the limited keys the app no longer uses
# Nothing is ever deleted from the store that is being copied from. Both stores must run (rustfs.enabled and
# minio.enabled in the chart). All traffic stays in the cluster: the work runs inside the RustFS pod with its own `rc`.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
export KUBECONFIG="${KUBECONFIG:-$HOME/.kube/config}"

ENV_NAME="${1:-}" STEP="${2:-}"
[[ "$ENV_NAME" =~ ^(stage|ideapad)$ && "$STEP" =~ ^(copy|verify|copy-back|app-key|drop-old-keys|switch-help)$ ]] \
  || { echo "usage: $0 <stage|ideapad> <switch-help|copy|verify|copy-back|app-key|drop-old-keys>" >&2; exit 1; }
NS=mindforge; [[ "$ENV_NAME" != stage ]] || NS=mindforge-stage
SECRETS="k8s/secrets.${ENV_NAME}.env"
KEY_PREFIX=mindforge-app-
die() { echo "move-object-store: $*" >&2; exit 1; }
get() { grep -m1 "^$1=" "$SECRETS" | cut -d= -f2- || true; }

if [[ "$STEP" == switch-help ]]; then
  me="bash scripts/move-object-store.sh $ENV_NAME"
  if [[ "$ENV_NAME" == stage ]]; then
    deploy() { echo "bash scripts/staging.sh up $1"; }
  else
    deploy() { echo "in values-ideapad.yaml: $(sed 's/--set //g; s/ /, /g' <<<"$1"); merge, then bash scripts/deploy-by-hand.sh"; }
  fi
  cat <<HELP
Move ($ENV_NAME, namespace $NS)
 1. start RustFS beside MinIO:   $(deploy "--set rustfs.enabled=true")
 2. copy and compare:            $me copy && $me verify
 3. switch the app over:         $(deploy "--set rustfs.enabled=true --set objectStore.engine=rustfs")
 4. straight after that deploy:  $me copy && $me verify     (files uploaded during step 3)
 5. limited key for the app:     $me app-key; deploy again as in step 3; $me drop-old-keys
 6. change the nightly off-site backup from minio-0 to rustfs-0 (docs/object-storage.md)
Go back (any time while MinIO still runs)
 a. $me copy-back
 b. after step 5 only: in $SECRETS set MINIO_ACCESS_KEY and MINIO_SECRET_KEY to the values of MINIO_ROOT_USER and MINIO_ROOT_PASSWORD
 c. $(deploy "--set rustfs.enabled=true --set objectStore.engine=minio")
 d. straight after that deploy: $me copy-back
HELP
  exit 0
fi

# Runs in the RustFS pod, whose environment holds the root key of both stores.
IN_POD="$(cat <<'POD'
set -euo pipefail
T="$(mktemp -d)"; trap 'rm -rf "$T"' EXIT
export RC_CONFIG_DIR="$T"
cred="$(jq -rn '(env.RUSTFS_ACCESS_KEY | @uri) + ":" + (env.RUSTFS_SECRET_KEY | @uri)')"
export RC_HOST_minio="http://$cred@minio-store:9000" RC_HOST_rustfs="http://$cred@127.0.0.1:9000"
die() { echo "$*" >&2; exit 1; }

buckets() { rc --json ls "$1/" </dev/null | jq -r '.items[].key'; }
# Prints whether the bucket has a public rule and leaves it in $T/policy.json. A failed read stops the run.
public() { rc bucket anonymous get-json "$1" </dev/null > "$T/policy.json"; jq 'has("Statement")' "$T/policy.json"; }

copy() { # <from> <to> [mirror flags]
  local from="$1" to="$2" list b rule; shift 2
  list="$(buckets "$from")"; [ -n "$list" ] || die "$from has no buckets; refusing to go on"
  for b in $list; do
    echo "$b"
    rc bucket create "$to/$b" --ignore-existing </dev/null >/dev/null
    rc mirror "$from/$b/" "$to/$b/" --summary "$@" </dev/null
    rule="$(public "$from/$b")"
    if [ "$rule" = true ]; then rc bucket anonymous set-json "$T/policy.json" "$to/$b" </dev/null >/dev/null; fi
  done
}

objects() { # <store/bucket> -> "<size> <key>" lines
  rc --json ls -r "$1/" </dev/null | jq -r 'if .truncated then error("incomplete listing") else .items[] end | select(.is_dir | not) | "\(.size_bytes) \(.key)"' | LC_ALL=C sort
}
fingerprint() {
  local sum type
  sum="$(rc cat "$1" </dev/null | sha256sum | cut -d' ' -f1)"
  type="$(rc --json stat "$1" </dev/null | jq -r '.content_type')"
  echo "$sum $type"
}

verify() { # <from> <to> <exact|contains>
  local from="$1" to="$2" list b bad=0 line key a z n
  list="$(buckets "$from")"; [ -n "$list" ] || die "$from has no buckets"
  for b in $list; do
    objects "$from/$b" > "$T/from"; objects "$to/$b" > "$T/to"
    for s in from to; do
      eval "name=\$$s"
      awk -v n="$b on $name" '{ s += $1 } END { printf "%s: %d objects, %.0f bytes\n", n, NR, s }' "$T/$s"
    done
    LC_ALL=C comm -23 "$T/from" "$T/to" > "$T/missing"; LC_ALL=C comm -13 "$T/from" "$T/to" > "$T/extra"
    if [ -s "$T/missing" ]; then bad=1; sed "s|^|  missing or another size on $to: |" "$T/missing"; fi
    if [ "$3" = exact ] && [ -s "$T/extra" ]; then bad=1; sed "s|^|  only on $to: |" "$T/extra"; fi
    a="$(public "$from/$b")"; z="$(public "$to/$b")"
    [ "$a" = "$z" ] || { bad=1; echo "  the rule for who may read it differs"; }
    LC_ALL=C comm -12 "$T/from" "$T/to" > "$T/both"
    n=0
    while IFS= read -r line <&3; do
      n=$((n + 1)); [ $((n % 500)) != 0 ] || echo "  compared $n"
      key="${line#* }"
      a="$(fingerprint "$from/$b/$key")"; z="$(fingerprint "$to/$b/$key")"
      [ "$a" = "$z" ] || { bad=1; echo "  different content or type: $key"; }
    done 3< "$T/both"
  done
  [ "$bad" = 0 ] || die "the stores differ: run copy again, then verify"
  echo "OK: everything on $from is on $to, byte for byte"
}

app_key() { # <user> <bucket>...; the secret comes on stdin
  local user="$1" secret have b; shift
  IFS= read -r secret
  have="$(buckets rustfs)"
  for b in "$@"; do echo "$have" | grep -qx "$b" || die "bucket $b does not exist in RustFS; start the app on RustFS first"; done
  jq -n '($ARGS.positional | map("arn:aws:s3:::" + .)) as $b | {Version: "2012-10-17", Statement: [
    {Effect: "Allow", Resource: $b, Action: ["s3:ListBucket", "s3:GetBucketLocation", "s3:ListBucketMultipartUploads"]},
    {Effect: "Allow", Resource: ($b | map(. + "/*")), Action: ["s3:GetObject", "s3:PutObject", "s3:DeleteObject", "s3:AbortMultipartUpload", "s3:ListMultipartUploadParts"]}
  ]}' --args "$@" > "$T/app.json"
  rc admin policy create rustfs mindforge-app "$T/app.json" </dev/null
  trap 'rc admin user rm rustfs "$NEW_USER" </dev/null >/dev/null 2>&1 || true; rm -rf "$T"' EXIT
  NEW_USER="$user"
  rc admin user add rustfs "$user" "$secret" </dev/null
  rc admin policy attach rustfs mindforge-app --user "$user" </dev/null
  export RC_HOST_app="http://$user:$secret@127.0.0.1:9000"
  for b in "$@"; do
    echo ok | rc pipe "app/$b/.key-check/$user" >/dev/null
    [ "$(rc cat "app/$b/.key-check/$user" </dev/null)" = ok ] || die "the new key cannot read back from $b"
    rc rm "app/$b/.key-check/$user" </dev/null >/dev/null
  done
  if rc admin user ls app </dev/null >/dev/null 2>&1; then die "the new key can administer the store; not using it"; fi
  if rc bucket create "app/key-check-$$" </dev/null >/dev/null 2>&1; then
    rc rb "rustfs/key-check-$$" </dev/null >/dev/null; die "the new key can create buckets; not using it"
  fi
  trap 'rm -rf "$T"' EXIT
}

drop_old_keys() { # <key prefix> <key to keep>
  local u list
  list="$(rc --json admin user ls rustfs </dev/null | jq -r --arg p "$1" --arg keep "$2" '.users[].accessKey | select(startswith($p) and . != $keep)')"
  for u in $list; do rc admin user rm rustfs "$u" </dev/null; done
}

"$@"
POD
)"
in_pod() { kubectl -n "$NS" exec -i rustfs-0 -c rustfs -- sh -c "$IN_POD" move-object-store "$@"; }

live="$(kubectl -n "$NS" get service minio -o jsonpath='{.spec.selector.app}')"
[[ "$live" == minio || "$live" == rustfs ]] || die "cannot tell which store the app uses in $NS"
kubectl -n "$NS" get pod rustfs-0 >/dev/null || die "RustFS does not run in $NS: deploy with rustfs.enabled=true first"
if [[ "$STEP" =~ ^(copy|verify|copy-back)$ ]]; then
  kubectl -n "$NS" get service minio-store >/dev/null || die "MinIO is off in $NS: deploy with minio.enabled=true first"
fi

case "$STEP" in
  copy)
    if [[ "$live" == minio ]]; then in_pod copy minio rustfs --overwrite --remove </dev/null; else in_pod copy minio rustfs </dev/null; fi ;;
  verify)
    if [[ "$live" == minio ]]; then in_pod verify minio rustfs exact </dev/null; else in_pod verify minio rustfs contains </dev/null; fi ;;
  copy-back)
    in_pod copy rustfs minio </dev/null; in_pod verify rustfs minio contains </dev/null ;;
  app-key)
    [[ "$live" == rustfs ]] || die "the app still uses MinIO, which would refuse the new key; switch first"
    [[ -f "$SECRETS" ]] || die "$SECRETS not found"
    config() { kubectl -n "$NS" get configmap mindforge-config -o "jsonpath={.data.$1}"; }
    bucket="$(config MINIO_BUCKET)"; private="$(config MINIO_PRIVATE_BUCKET)"
    [[ -n "$bucket" ]] || die "MINIO_BUCKET is not set in the ConfigMap"
    user="${KEY_PREFIX}$(date -u +%Y%m%d%H%M%S)" secret="$(openssl rand -hex 24)"
    in_pod app_key "$user" "$bucket" "${private:-$bucket-private}" "$bucket-videos" <<<"$secret"
    new="$(mktemp k8s/secrets.XXXXXX.env)"; trap 'rm -f "$new"' EXIT   # matches .gitignore's k8s/secrets.*.env
    { grep -vE '^MINIO_(ACCESS|SECRET)_KEY=' "$SECRETS"; printf 'MINIO_ACCESS_KEY=%s\nMINIO_SECRET_KEY=%s\n' "$user" "$secret"; } > "$new"
    cp -p "$SECRETS" "${SECRETS%.env}.before-app-key-$(date +%Y%m%d-%H%M%S).env"
    mv "$new" "$SECRETS"
    echo "$SECRETS now holds the limited key $user. Deploy to apply it, then run drop-old-keys; the previous file is beside it." ;;
  drop-old-keys)
    used="$(kubectl -n "$NS" get secret mindforge-secrets -o jsonpath='{.data.MINIO_ACCESS_KEY}' | base64 -d)"
    [[ "$used" == "$KEY_PREFIX"* ]] || die "the app does not use a limited key yet: run app-key and deploy"
    [[ "$(get MINIO_ACCESS_KEY)" == "$used" ]] || die "$SECRETS holds another key than the cluster: deploy first"
    kubectl -n "$NS" rollout status deployment/backend --timeout=60s
    in_pod drop_old_keys "$KEY_PREFIX" "$used" </dev/null
    echo "only $used is left" ;;
esac
