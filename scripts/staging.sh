#!/usr/bin/env bash
# scripts/staging.sh <up|strict|test|load|down|check> — a throwaway copy of the app in its own namespaces (mindforge-stage*),
# to try a release or a chart change before the live site gets it. Guide: docs/staging.md.
#   up [helm args]    deploy IMAGE_TAG (default: this checkout's commit; its images must already be in k3s)
#   test              smoke test: pages, sign-in, an assessment attempt, isolation; exits 1 when the release is not fit
#   load              one minute of steady traffic, then probe failures, restarts and CPU throttling
#   down              delete the copy with its data
#   strict            the live site's limited database users and encrypted connections; run up again to apply
#   check             up + strict + up + test + down, the gate scripts/deploy-by-hand.sh runs before it touches the live site
# It holds only generated demo data and made-up secrets, sends no email (ENV=development) and has no public address.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

NS=mindforge-stage
HOST=stage.sadhaklab.in
SECRETS=k8s/secrets.stage.env
export KUBECONFIG="${KUBECONFIG:-$HOME/.kube/config}"
K6_IMAGE=grafana/k6:1.8.3
# The demo accounts' password, from the one place that already states it.
DEMO_PASSWORD="$(sed -nE 's/^ *E2E_LEARNER_PASSWORD: *//p' .github/workflows/e2e.yml | head -1)"
die() { echo "staging: $*" >&2; exit 1; }
secret() { grep -m1 "^$1=" "$SECRETS" | cut -d= -f2-; }
psql_stage() { kubectl -n "$NS" exec -i postgres-0 -- sh -c 'psql -qAt -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"'; }
api_url() { echo "http://$(kubectl -n "$NS" get svc backend -o jsonpath='{.spec.clusterIP}'):8080"; }

make_secrets() {
  [[ ! -f "$SECRETS" ]] || return 0
  local pg redis minio k
  pg="$(openssl rand -hex 16)" redis="$(openssl rand -hex 16)" minio="$(openssl rand -hex 16)"
  (umask 077; {
    echo "POSTGRES_USER=mindforge"; echo "POSTGRES_PASSWORD=$pg"; echo "POSTGRES_DB=mindforge"
    echo "DATABASE_URL=postgres://mindforge:$pg@postgres:5432/mindforge?sslmode=disable"
    echo "LABPROXY_DB_URL=postgres://mindforge:$pg@postgres:5432/mindforge?sslmode=disable"
    echo "REDIS_PASSWORD=$redis"
    echo "REDIS_URL=redis://:$redis@redis:6379/0"; echo "LABPROXY_REDIS_URL=redis://:$redis@redis:6379/0"
    echo "MINIO_ROOT_USER=stage"; echo "MINIO_ACCESS_KEY=stage"
    echo "MINIO_ROOT_PASSWORD=$minio"; echo "MINIO_SECRET_KEY=$minio"
    echo "ENCRYPTION_KEY=$(openssl rand -hex 16)"
    for k in JWT_SECRET COOKIE_SECRET LAB_TOKEN_SECRET PRESENCE_ID_SECRET DIGEST_UNSUBSCRIBE_SECRET METRICS_TOKEN CAPTCHA_BYPASS_SECRET; do
      echo "$k=$(openssl rand -hex 32)"
    done
  } > "$SECRETS")
  # Everything else in the example (outside services) stays empty: staging must not reach a real account.
  comm -23 <(grep -oE '^[A-Z_][A-Z0-9_]*' k8s/secrets.env.example | sort -u) <(grep -oE '^[A-Z_][A-Z0-9_]*' "$SECRETS" | sort -u) | sed 's/$/=/' >> "$SECRETS"
}

up() {
  local tag free; tag="${IMAGE_TAG:-$(git rev-parse --short=8 HEAD)}"
  free="$(awk '/MemAvailable/ {print int($2/1024)}' /proc/meminfo)"
  (( free >= 2000 )) || die "only ${free} MB of memory is free; a copy needs 2000 MB to leave the live site alone"
  kubectl -n "$NS" get deploy backend >/dev/null 2>&1 || bash scripts/cpu-room.sh 1000
  make_secrets
  # A new copy starts with plain URLs; after `harden-datastores.sh stage tls` it is as strict as the live site.
  local plaintext=true; [[ "$(secret DATABASE_URL)" != *sslmode=verify-full* ]] || plaintext=false
  local minio; minio="$(sed -nE '/^minio:/,/^[^ ]/ s/^  image: *//p' k8s/chart/mindforge/values-ideapad.yaml)"
  # The live chart and images; only names, size and outside services differ. No Piston: a second privileged pod would
  # share the host's cgroup tree with the live one.
  IMAGE_TAG="$tag" LOCAL_IMAGES=1 DOMAIN=mindforge-stage.local PUBLIC_HOST="$HOST" bash scripts/deploy-k8s.sh stage \
    --set postgres.inCluster=true --set "minio.image=$minio" --set gateway.httpPort=8000 --set gateway.httpsPort=8443 --set preview.enabled=false \
    --set datastoreTLS.enabled=true --set datastoreTLS.plaintext="$plaintext" --set networkPolicy.defaultDeny.enabled=true \
    --set piston.enabled=false --set config.ENV=development --set config.SMTP_HOST=localhost \
    --set-string config.AUTH_RATE_LIMIT_MAX=5000 --set-string config.PUBLIC_RATE_LIMIT_MAX=100000 "$@"
}

run_k6() {
  local script="$1"; shift
  docker run --rm --network host -v "$PWD/e2e/load:/load:ro" -e "API_URL=$(api_url)" -e "SITE_HOST=$HOST" \
    -e LEARNER_EMAIL=student@sadhaklab.in -e AUTHOR_EMAIL=instructor@sadhaklab.in -e "SMOKE_PASSWORD=$DEMO_PASSWORD" \
    -e "CAPTCHA_BYPASS_SECRET=$(secret CAPTCHA_BYPASS_SECRET)" "$@" "$K6_IMAGE" run --quiet "/load/$script"
}

smoke() {
  local fail=0 path want got lab
  bad() { echo "FAIL: $*" >&2; fail=1; }
  while read -r path want; do
    got=000
    for _ in 1 2 3 4 5 6; do
      got="$(curl -s -o /dev/null -m 20 -w '%{http_code}' -H "Host: $HOST" "http://127.0.0.1$path" || true)"
      [[ "$got" == "$want" ]] && break; sleep 5
    done
    [[ "$got" == "$want" ]] || bad "$path answered $got, want $want"
  done <<'PATHS'
/ 200
/login 200
/courses 200
/api/public/courses 200
/api/auth/me 401
/lab-ws/health 200
PATHS
  # The data stores must be closed to every other namespace. The cluster API is open to all pods, so seeing it proves the check can tell.
  local probe='for t in kubernetes.default:443 postgres.'"$NS"':5432 redis.'"$NS"':6379 redis.'"$NS"':6380 minio.'"$NS"':9000; do nc -z -w 3 ${t%:*} ${t#*:} 2>/dev/null && echo "open $t"; done; true'
  got="$(kubectl -n default run "stage-probe-$RANDOM" --rm -i --quiet --restart=Never --image=postgres:16-alpine --image-pull-policy=IfNotPresent --command -- sh -c "$probe" 2>/dev/null || echo "probe did not run")"
  [[ "$got" == "open kubernetes.default:443" ]] || bad "from another namespace, want only the cluster API reachable, got: ${got:-nothing}"

  lab="$(psql_stage <<<"SELECT id FROM lab_definitions WHERE lab_type = 'code' AND scope = 'standalone' AND is_published ORDER BY created_at, id LIMIT 1")"
  run_k6 smoke.js -e PACE_SECONDS=0.5 -e LIMIT_SCALE=3 ${lab:+-e "LAB_ID=$lab"} || bad "the API smoke run missed its limits"
  if kubectl -n "$NS" logs deploy/backend --tail=-1 | grep -q -E 'permission denied for|violates row-level security'; then
    kubectl -n "$NS" logs deploy/backend --tail=-1 | grep -m3 -E 'permission denied for|violates row-level security' >&2; bad "the app's database user lacks a right"
  fi
  (( fail == 0 )) || return 1
  echo "staging smoke test passed"
}

# The limited database users and verified TLS of the live site (docs/server-hardening.md); needs a running copy, applies with the next up.
strict() {
  bash scripts/harden-datastores.sh stage users; bash scripts/harden-datastores.sh stage tls
  # The next up starts these again. Old and new pods side by side do not fit next to the live site's CPU requests, and
  # Postgres would stay Pending.
  kubectl -n "$NS" scale deploy --all --replicas=0
}

# cpu.stat counters of one pod: periods, throttled periods
cpu_stat() { kubectl -n "$NS" exec "deploy/$1" -- cat /sys/fs/cgroup/cpu.stat 2>/dev/null | awk '/^nr_periods/ {p=$2} /^nr_throttled/ {t=$2} END {print p+0, t+0}'; }

load() {
  local d before="" since restarts unhealthy rc=0
  since="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  for d in backend frontend; do before+="$d $(cpu_stat "$d")"$'\n'; done
  run_k6 site.js ${HOME_RATE:+-e "HOME_RATE=$HOME_RATE"} ${COURSES_RATE:+-e "COURSES_RATE=$COURSES_RATE"} ${API_RATE:+-e "API_RATE=$API_RATE"} ${DURATION:+-e "DURATION=$DURATION"} || rc=1
  while read -r d p0 t0; do
    [[ -n "$d" ]] || continue
    read -r p1 t1 < <(cpu_stat "$d")
    awk -v d="$d" -v p=$((p1 - p0)) -v t=$((t1 - t0)) 'BEGIN {printf "%s: CPU limit hit in %.0f%% of %d slices\n", d, p ? 100*t/p : 0, p}'
  done <<<"$before"
  restarts="$(kubectl -n "$NS" get pods -o jsonpath='{range .items[*]}{.status.containerStatuses[*].restartCount}{"\n"}{end}' | tr ' ' '\n' | awk '{s+=$1} END {print s+0}')"
  unhealthy="$(kubectl -n "$NS" get events --field-selector reason=Unhealthy -o json | python3 -c 'import json,sys; s=sys.argv[1]; print(sum(1 for e in json.load(sys.stdin)["items"] if (e.get("lastTimestamp") or "") > s))' "$since")"
  kubectl top pods -n "$NS" 2>/dev/null || true
  echo "failed probes during the run: $unhealthy, restarts since the copy started: $restarts"
  (( rc == 0 && unhealthy == 0 ))
}

down() {
  kubectl delete namespace "$NS" "$NS-labs" "$NS-piston" --ignore-not-found --timeout=3m
  rm -f "$SECRETS" k8s/secrets.stage.before-*.env
}

cmd="${1:-}"; shift || true
case "$cmd" in
  up) up "$@" ;;
  test) smoke ;;
  load) load ;;
  down) down ;;
  check) trap down EXIT; up "$@"; strict; up "$@"; smoke ;;
  strict) strict ;;
  *) die "usage: $0 <up|strict|test|load|down|check> [extra helm args for up/check]" ;;
esac
