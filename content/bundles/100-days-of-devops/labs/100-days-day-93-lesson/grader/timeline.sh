cd /home/labuser/work/day-93 || exit 1
[ -f timeline.txt ] || { echo "timeline.txt not found"; exit 1; }
python3 - <<'PY'
import sys, collections
def fail(m): print(m); sys.exit(1)
per = collections.OrderedDict()
rows = []
for l in open(".orig/access.log"):
    t, _, ep, st, lat = l.split()
    rows.append((t, ep, st)); a = per.setdefault(t[11:16], [0, 0]); a[0] += 1; a[1] += st[0] == "5"
bad = {m: v[1] * 5 >= v[0] for m, v in per.items()}
mins = list(per)
first = next(m for i, m in enumerate(mins) if all(bad[x] for x in mins[i:]))
by = collections.defaultdict(lambda: [0, 0])
for t, ep, st in rows:
    if t[11:16] >= first: by[ep][0] += 1; by[ep][1] += st[0] == "5"
eps = sorted(e for e, v in by.items() if v[1] * 5 >= v[0])
kv = {}
for l in open("timeline.txt"):
    if "=" in l: k, v = l.strip().split("=", 1); kv[k.strip()] = v.strip()
if kv.get("first_bad_minute") != first: fail("first_bad_minute is wrong: it is the first minute after which every minute stays at 20 percent errors or more")
if kv.get("bad_endpoints") != ",".join(eps): fail("bad_endpoints is wrong: list the paths with 20 percent or more 5xx from that minute to the end, sorted, comma separated, no spaces")
PY
