cd /home/labuser/work/day-94 || exit 1
[ -x chaos.sh ] && [ -x supervisor.sh ] || { echo "chaos.sh and supervisor.sh must exist and be executable"; exit 1; }
T=$(mktemp -d); trap 'kill $(jobs -p) 2>/dev/null; rm -rf "$T"' EXIT
cp chaos.sh supervisor.sh "$T/"
printf '#!/bin/bash\necho $$ >> "${PIDLOG:-$(dirname "$0")/worker.pids}"\ntrap "exit 0" TERM\nwhile true; do sleep 0.2; done\n' > "$T/worker.sh"; chmod +x "$T/worker.sh"
cd "$T"
export RESTART_DELAY=0.1
out=$(timeout 20 ./chaos.sh 3 2>/dev/null); rc=$?
[ "$rc" = 0 ] || { echo "chaos.sh 3 must exit 0 when the worker recovers every time (exit $rc)"; exit 1; }
CH_OUT="$out" python3 - "$T/worker.pids" <<'PY' || exit 1
import os, re, sys
def fail(m): print(m); sys.exit(1)
if not os.path.exists(sys.argv[1]): fail("worker.pids does not exist: the experiment must really start ./worker.sh through your supervisor")
pids = [l.strip() for l in open(sys.argv[1]) if l.strip()]
rows = re.findall(r"^kill=(\d+) old=(\d+) new=(\d+) recovery_ms=(\d+)$", os.environ["CH_OUT"], re.M)
if len(rows) != 3: fail("expected 3 lines like: kill=1 old=PID new=PID recovery_ms=N")
if len(pids) != 4: fail("the worker was started %d times, expected 1 start and 3 restarts" % len(pids))
for i, (k, old, new, ms) in enumerate(rows, 1):
    if int(k) != i or old != pids[i - 1] or new != pids[i]: fail("kill %d does not match the pids the worker really had (old=%s new=%s)" % (i, old, new))
    if int(ms) > 3000: fail("recovery took too long")
m = re.search(r"^summary kills=3 max_recovery_ms=(\d+)$", os.environ["CH_OUT"], re.M)
if not m or int(m.group(1)) != max(int(r[3]) for r in rows): fail("summary line must be: summary kills=3 max_recovery_ms=<largest recovery_ms>")
PY
sleep 0.3
kill -0 "$(tail -n1 "$T/worker.pids")" 2>/dev/null && { echo "chaos.sh left the worker running: stop the supervisor when the experiment ends"; exit 1; }
rm -f worker.pids
MAX_RESTARTS=0 RECOVERY_TIMEOUT_MS=500 timeout 10 ./chaos.sh 1 >/dev/null 2>&1; rc=$?
[ "$rc" = 124 ] && { echo "chaos.sh hangs when the worker does not come back: honour RECOVERY_TIMEOUT_MS"; exit 1; }
[ "$rc" != 0 ] || { echo "chaos.sh must exit non-zero when the worker does not recover (try MAX_RESTARTS=0 RECOVERY_TIMEOUT_MS=500 ./chaos.sh 1)"; exit 1; }
exit 0
