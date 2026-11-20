cd /home/labuser/work/day-99
cat > deploy.sh <<'EOF2'
#!/bin/bash
# usage: deploy.sh ARTIFACT.tar.gz   run in the deployment root; env: PORT (default 18990), HEALTH_TIMEOUT seconds (default 5)
cd "$(dirname "$(readlink -f "$0")")" || exit 1
root=$PWD
[ -f app.env ] && . ./app.env
PORT=${PORT:-18990}; export PORT
timeout=${HEALTH_TIMEOUT:-5}
art=$1
[ -f "$art" ] || { echo "artifact not found: $art" >&2; exit 2; }
mkdir -p releases run logs
tmp=$(mktemp -d releases/.new.XXXXXX)
tar -xzf "$art" -C "$tmp" 2>/dev/null && [ -s "$tmp/VERSION" ] || { rm -rf "$tmp"; echo "cannot unpack $art" >&2; exit 2; }
version=$(cat "$tmp/VERSION")
rm -rf "releases/$version"; mv "$tmp" "releases/$version"
prev=$(readlink current 2>/dev/null | sed 's#^releases/##')

log() { echo "$(date -u +%Y-%m-%dT%H:%M:%SZ) $*" >> deploy.log; }
stop() {
  [ -f run/app.pid ] || return 0
  pid=$(cat run/app.pid); kill "$pid" 2>/dev/null
  for _ in $(seq 20); do kill -0 "$pid" 2>/dev/null || break; sleep 0.1; done
  rm -f run/app.pid
}
start() { (cd current; nohup python3 main.py >> "$root/logs/app.log" 2>&1 < /dev/null & echo $! > "$root/run/app.pid"); }
switch() { ln -sfn "releases/$1" current.tmp && mv -T current.tmp current; }
healthy() { # healthy VERSION: the process is alive, /healthz is 200 and /version matches, within the timeout
  local end=$(( $(date +%s%N) / 1000000 + timeout * 1000 ))
  while [ $(( $(date +%s%N) / 1000000 )) -lt "$end" ]; do
    kill -0 "$(cat run/app.pid 2>/dev/null)" 2>/dev/null || return 1
    curl -sf --max-time 1 "http://127.0.0.1:$PORT/healthz" >/dev/null 2>&1 \
      && [ "$(curl -sf --max-time 1 "http://127.0.0.1:$PORT/version" 2>/dev/null)" = "$1" ] && return 0
    sleep 0.1
  done
  return 1
}

stop; switch "$version"; start
if healthy "$version"; then
  log "deployed $version"; echo "deployed $version"; exit 0
fi
echo "deploy of $version failed" >&2
stop
if [ -n "$prev" ] && [ "$prev" != "$version" ] && [ -d "releases/$prev" ]; then
  switch "$prev"; start
  healthy "$prev" && { log "rollback to $prev after failed $version"; echo "deploy of $version failed, rolled back to $prev"; } || echo "rollback to $prev failed too" >&2
fi
exit 1
EOF2
chmod +x deploy.sh
