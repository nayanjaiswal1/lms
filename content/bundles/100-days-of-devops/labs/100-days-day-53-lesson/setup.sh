#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-53
mkdir -p "$D/.orig"
ci-up >/dev/null
if [ ! -e "$D/.seeded" ]; then
  ci-repo deploy-lab "$D/deploy-lab" >/dev/null
  cd "$D/deploy-lab"
  mkdir -p deploy
  cat > deploy/lib.sh <<'EOF'
# Simulated servers for the lab. The caller sets ROOT to a directory that has servers/ and releases/.
log() { echo "$*" >> "$ROOT/events.log"; }
# deploy_to SERVER VERSION: put a release on a server (copies the release's health answer)
deploy_to() {
  mkdir -p "$ROOT/servers/$1"
  cp "$ROOT/releases/$2/health" "$ROOT/servers/$1/health"
  echo "$2" > "$ROOT/servers/$1/version"
  log "deploy $1 $2"
}
# healthy SERVER: exit status 0 when the server answers ok
healthy() {
  log "check $1"
  [ "$(cat "$ROOT/servers/$1/health" 2>/dev/null)" = ok ]
}
# current SERVER: print the version a server runs (empty when none)
current() { cat "$ROOT/servers/$1/version" 2>/dev/null || true; }
EOF
  cp deploy/lib.sh "$D/.orig/lib.sh"
  printf '# deploy-lab\n\nScripts in deploy/ source deploy/lib.sh and are called as ROOT=<dir> deploy/<script>.sh ...\n' > README.md
  git add -A && git commit -qm "initial: simulated servers library" && git push -q origin main
  git rev-parse HEAD > "$D/.orig/seed-sha"
  cat > "$D/README.txt" <<'EOF'
Repository: deploy-lab/. deploy/lib.sh simulates servers: deploy_to, healthy, current (read it). Write the three scripts in deploy/.
A throw-away practice area: mkdir -p /tmp/play/releases/v1 /tmp/play/servers/s1 ... then run ROOT=/tmp/play deploy/rolling.sh v2 s1 s2 s3
EOF
  touch "$D/.seeded"
fi
