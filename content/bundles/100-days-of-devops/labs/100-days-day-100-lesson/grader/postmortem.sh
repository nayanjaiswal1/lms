D=/home/labuser/work/day-100
export PORT=18991
errs() { grep -E ' [0-9]+$' "$D/logs/app.log" 2>/dev/null | awk '$4 >= 500 {print}'; }
cd "$D" || exit 1
[ -f postmortem.md ] || { echo "postmortem.md not found (start from postmortem-template.md)"; exit 1; }
python3 - <<'PY'
import re, sys
def fail(m): print(m); sys.exit(1)
errs = []
for l in open("logs/app.log"):
    m = re.match(r"^(\S+)T(\d\d:\d\d:\d\d)Z (\S+) (\S+) (\d{3})$", l.strip())
    if m and int(m.group(5)) >= 500: errs.append(m.group(2))
if not errs: fail("no failed requests recorded")
sec = lambda t: int(t[:2]) * 3600 + int(t[3:5]) * 60 + int(t[6:8])
text = open("postmortem.md").read()
low = text.lower()
for w in ("blame", "careless", "lazy", "stupid", "idiot", "incompetent", "fault of", "should have known"):
    if w in low: fail("the postmortem must be blameless: describe what the system and process allowed, not who to blame (found '%s')" % w)
parts = re.split(r"^## +(.+?)\s*$", text, flags=re.M)
secs = {parts[i].strip().lower(): parts[i + 1] for i in range(1, len(parts) - 1, 2)}
need = ["summary", "impact", "timeline", "root cause", "resolution", "what went well", "what went wrong", "action items"]
for n in need:
    if n not in secs: fail("missing section: ## " + n.title())
    body = "\n".join(l for l in secs[n].split("\n") if l.strip() and not l.strip().startswith("("))
    if len(re.sub(r"\s", "", body)) < 25: fail("section '%s' is empty or too short" % n)
imp = secs["impact"]
def field(name, pat):
    m = re.search(r"^%s:[ \t]*(%s)[ \t]*$" % (name, pat), imp, re.M)
    if not m: fail("Impact needs a line '%s: <value>'" % name)
    return m.group(1)
failed = int(field("Failed requests", r"\d+"))
if abs(failed - len(errs)) > 2: fail("Failed requests is wrong: count the responses with status 5xx in logs/app.log (expected about %d)" % len(errs))
st = field("Started", r"\d\d:\d\d:\d\d"); mi = field("Mitigated", r"\d\d:\d\d:\d\d")
if abs(sec(st) - sec(errs[0])) > 2: fail("Started must be the time of the first failed request (UTC)")
if abs(sec(mi) - sec(errs[-1])) > 2: fail("Mitigated must be the time of the last failed request (UTC)")
tl = re.findall(r"^- (\d\d:\d\d:\d\d)[ \t]+(.+)$", secs["timeline"], re.M)
if len(tl) < 3: fail("the timeline needs at least 3 lines like: - 14:05:09 what happened")
ts = [sec(t) for t, _ in tl]
if ts != sorted(ts): fail("timeline entries must be in time order")
if not any(abs(t - sec(st)) <= 2 for t in ts) or not any(abs(t - sec(mi)) <= 2 for t in ts): fail("the timeline must include the Started and the Mitigated times")
if not any("1.2.0" in d for _, d in tl): fail("the timeline must mention the deploy of 1.2.0")
rc = secs["root cause"].lower()
if "1.2.0" not in rc or not any(w in rc for w in ("qty", "quantity", "bulk", "pricing")): fail("Root cause must name the release (1.2.0) and the mechanism (large quantities / the bulk pricing path)")
acts = [l for l in secs["action items"].split("\n") if l.strip().startswith("-")]
if len(acts) < 3: fail("list at least 3 action items, one per line starting with '-'")
for a in acts:
    if "owner:" not in a.lower() or "due:" not in a.lower(): fail("every action item needs 'owner:' and 'due:' (bad line: %s)" % a.strip()[:60])
if not any(re.search(r"test|canary|alert|monitor|check", a, re.I) for a in acts): fail("at least one action item must prevent a repeat (a test, a canary, an alert or a check)")
PY
