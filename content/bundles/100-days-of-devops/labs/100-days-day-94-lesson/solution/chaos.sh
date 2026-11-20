cd /home/labuser/work/day-94
cat > chaos.sh <<'EOF2'
#!/bin/bash
cd "$(dirname "$0")"
n=${1:-3}; tmo=${RECOVERY_TIMEOUT_MS:-3000}; export PIDLOG=${PIDLOG:-./worker.pids}
: > "$PIDLOG"
now_ms() { date +%s%3N; }
last() { tail -n1 "$PIDLOG"; }
wait_new() { local deadline=$(( $(now_ms) + tmo )); while [ "$(now_ms)" -lt "$deadline" ]; do [ -n "$(last)" ] && [ "$(last)" != "$1" ] && return 0; sleep 0.05; done; return 1; }
./supervisor.sh ./worker.sh >/dev/null 2>&1 & sup=$!
rc=0; max=0
if wait_new ""; then
  for i in $(seq 1 "$n"); do
    old=$(last); t0=$(now_ms); kill -9 "$old"
    if wait_new "$old"; then ms=$(( $(now_ms) - t0 )); echo "kill=$i old=$old new=$(last) recovery_ms=$ms"; [ "$ms" -gt "$max" ] && max=$ms
    else echo "kill=$i old=$old new=none recovery_ms=-1"; rc=1; break; fi
  done
else echo "worker never started" >&2; rc=1; fi
kill -TERM "$sup" 2>/dev/null; wait "$sup" 2>/dev/null
echo "summary kills=$n max_recovery_ms=$max"
exit $rc
EOF2
chmod +x chaos.sh
