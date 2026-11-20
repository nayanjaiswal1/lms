cd /home/labuser/work/day-94 || exit 1
[ -x supervisor.sh ] || { echo "supervisor.sh is missing or not executable (chmod +x supervisor.sh)"; exit 1; }
T=$(mktemp -d); trap 'kill $(jobs -p) 2>/dev/null; rm -rf "$T"' EXIT
printf '#!/bin/bash\necho $$ >> %s/crash.pids\nexit 1\n' "$T" > "$T/crash.sh"; chmod +x "$T/crash.sh"
RESTART_DELAY=0.1 MAX_RESTARTS=2 timeout 4 ./supervisor.sh "$T/crash.sh" >/dev/null 2>&1; rc=$?
[ "$rc" = 124 ] && { echo "the supervisor never gives up: MAX_RESTARTS is not honoured"; exit 1; }
[ "$rc" = 1 ] || { echo "after MAX_RESTARTS restarts the supervisor must exit with status 1, got $rc"; exit 1; }
n=$(wc -l < "$T/crash.pids"); [ "$n" = 3 ] || { echo "MAX_RESTARTS=2 means one start plus two restarts = 3 runs, saw $n"; exit 1; }
printf '#!/bin/bash\necho $$ >> %s/w.pids\ntrap "exit 0" TERM\nwhile true; do sleep 0.2; done\n' "$T" > "$T/w.sh"; chmod +x "$T/w.sh"
RESTART_DELAY=0.1 ./supervisor.sh "$T/w.sh" >/dev/null 2>&1 & sup=$!
for i in $(seq 20); do [ -s "$T/w.pids" ] && break; sleep 0.05; done
p1=$(tail -n1 "$T/w.pids"); [ -n "$p1" ] || { echo "the supervisor did not start the command"; exit 1; }
kill -9 "$p1"
for i in $(seq 30); do [ "$(tail -n1 "$T/w.pids")" != "$p1" ] && break; sleep 0.05; done
p2=$(tail -n1 "$T/w.pids")
[ "$p2" != "$p1" ] && kill -0 "$p2" 2>/dev/null || { echo "the killed command was not restarted"; exit 1; }
kill -TERM "$sup"; wait "$sup"; rc=$?
[ "$rc" = 0 ] || { echo "the supervisor must exit 0 when it is stopped with SIGTERM, got $rc"; exit 1; }
sleep 0.3
kill -0 "$p2" 2>/dev/null && { echo "the command is still running after the supervisor was stopped (forward SIGTERM to the child)"; exit 1; }
exit 0
