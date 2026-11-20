D=/home/labuser/work/day-72
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
# gen SEED OUTDIR: deterministic access.log, app.jsonl, syslog.log for 2025-06-01 12:00-13:00 UTC with one incident
gen() {
python3 - "$1" "$2" <<'PY'
import random, sys, json, os
seed, out = int(sys.argv[1]), sys.argv[2]
os.makedirs(out, exist_ok=True)
r = random.Random(seed)
base = 1748779200
victim = r.choice(["/checkout", "/api/pay", "/api/invoices"])
up = r.choice(["payments-db", "ledger-db", "billing-cache"])
s = 1200 + r.randint(0, 600)
e = s + 720
ips = ["198.51.100.%d" % i for i in range(10, 22)]
paths = ["/", "/api/orders", "/api/items", "/health", "/login", victim]
hms = lambda t: "%02d:%02d:%02d" % ((base + t) // 3600 % 24, (base + t) % 3600 // 60, (base + t) % 60)
iso = lambda t: "2025-06-01T%sZ" % hms(t)
acc, app, sysl = [], [], []
n = 0
for t in range(3600):
    for _ in range(r.choice([0, 1, 1, 2])):
        p, ip = r.choice(paths), r.choice(ips)
        st = 404 if r.random() < 0.03 else (500 if r.random() < 0.004 else 200)
        if s <= t < e and p == victim and r.random() < 0.7:
            st = r.choice([502, 504])
        n += 1
        rid = "%016x" % r.getrandbits(64)
        rt = 5.0 + r.random() if st in (502, 504) else r.random() * 0.2
        acc.append('%s - - [01/Jun/2025:%s +0000] "GET %s HTTP/1.1" %d %d %.3f' % (ip, hms(t), p, st, r.randint(200, 5000), rt))
        if st in (502, 504):
            app.append((t, {"ts": iso(t), "level": "ERROR", "service": "api", "msg": "upstream timeout", "request_id": rid, "upstream": up}))
        elif r.random() < 0.1:
            app.append((t, {"ts": iso(t), "level": "INFO", "service": "api", "msg": "request handled", "request_id": rid}))
for k, m in enumerate(["retry budget exhausted", "cache refresh failed", "retry budget exhausted", "cache refresh failed", "disk quota near limit"]):
    t = r.randint(0, 3599)
    app.append((t, {"ts": iso(t), "level": "ERROR", "service": "api", "msg": m, "request_id": "%016x" % r.getrandbits(64)}))
for k in range(4):
    t = r.randint(0, 3599)
    app.append((t, {"ts": iso(t), "level": "WARN", "service": "api", "msg": "slow query", "request_id": "%016x" % r.getrandbits(64)}))
noise = [("sshd[812]", "Accepted publickey for deploy from 192.0.2.7"), ("cron[301]", "(root) CMD (run-parts /etc/cron.hourly)"),
         ("systemd[1]", "Started Session 41 of user deploy."), ("nginx[640]", "worker process 702 exited normally"), ("sshd[812]", "Received disconnect from 192.0.2.7")]
for k in range(36):
    t = r.randint(0, 3599)
    tag, m = r.choice(noise)
    sysl.append((t, "node1 %s: %s" % (tag, m)))
sysl += [(s - 100, "node1 %s[4121]: memory usage 98%%, evicting cache" % up),
         (s - 90, "node1 kernel: Out of memory: Killed process 4121 (%s) total-vm:4096000kB" % up),
         (s - 89, "node1 systemd[1]: %s.service: Main process exited, code=killed, status=9/KILL" % up),
         (s - 60, "node1 systemd[1]: %s.service: Scheduled restart job, restart counter is at 1." % up),
         (e, "node1 %s[6001]: ready to accept connections" % up)]
sysl.sort(key=lambda x: x[0])
app.sort(key=lambda x: x[0])
open(out + "/access.log", "w").write("\n".join(acc) + "\n")
open(out + "/app.jsonl", "w").write("\n".join(json.dumps(x[1], separators=(",", ":")) for x in app) + "\n")
open(out + "/syslog.log", "w").write("\n".join("Jun  1 %s %s" % (hms(x[0]), x[1]) for x in sysl) + "\n")
PY
}
gen 99 "$T/alt"
run() { timeout 20 bash "$@" 2>/dev/null </dev/null; }
S=$D/window.sh
[ -s "$S" ] || exit 1
ref() { python3 - "$@" <<'PY'
import sys, re
f, a, b = sys.argv[1:4]
u = sys.argv[4] if len(sys.argv) > 4 else None
for l in open(f):
    p = l.split(None, 5)
    tag = re.sub(r"\[\d+\]$", "", p[4].rstrip(":"))
    if a <= p[2] <= b and (u is None or tag == u):
        sys.stdout.write(l)
PY
}
# the incident window of the alt log starts between 12:20 and 12:30; use fixed windows that always contain events
chk() { ref "$@" > "$T/want"; run "$S" "$@" > "$T/got" || return 1; cmp -s "$T/got" "$T/want"; }
for f in "$T/alt/syslog.log" "$D/.orig/syslog.log"; do
  chk "$f" 12:00:00 12:59:59 || exit 1
  chk "$f" 12:15:00 12:35:00 || exit 1
  chk "$f" 12:15:00 12:35:00 kernel || exit 1
  chk "$f" 12:00:00 12:59:59 systemd || exit 1
  chk "$f" 12:00:00 12:59:59 sshd || exit 1
done
# the unit filter must be exact: a prefix is not a match
[ -n "$(ref "$T/alt/syslog.log" 12:00:00 12:59:59 sshd)" ] || exit 1
[ -z "$(run "$S" "$T/alt/syslog.log" 12:00:00 12:59:59 ssh)" ]
