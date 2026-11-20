R=secure-pipe; D=/home/labuser/work/day-52
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
python3 - <<'PY' || exit 1
import yaml, sys, re
d = yaml.safe_load(open(".gitea/workflows/build.yml"))
for s in d["jobs"]["build"]["steps"]:
    if re.search(r"\$\{\{\s*github\.event", s.get("run", "")): print("step '%s' still puts a github.event expression inside run:" % s.get("name")); sys.exit(1)
st = [s for s in d["jobs"]["build"]["steps"] if s.get("name") == "show commit"]
if not st or "head_commit.message" not in str((st[0].get("env") or {})): print("keep the step 'show commit' and give it an env variable that holds github.event.head_commit.message"); sys.exit(1)
names = [k for k, v in (st[0].get("env") or {}).items() if "head_commit.message" in str(v)]
if not any(re.search(r"\$\{?%s\b" % n, st[0].get("run", "")) for n in names): print("the step must print the message through its env variable (\"$NAME\")"); sys.exit(1)
PY
git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commits to origin main"; exit 1; }
MSG=$(git log -1 --format=%B | sed -e :a -e '/^\n*$/{$d;N;ba' -e '}')
[ "$MSG" = 'ok"; echo pwned > injected.txt; echo "' ] || { echo "the latest commit message must be exactly: ok\"; echo pwned > injected.txt; echo \""; exit 1; }
J=$(ci-latest $R)
echo "$J" | jq -e '[.runs[]|select(.path|test("build.yml"))]|length>=1 and all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "no green build.yml run for the hostile commit: push and wait"; exit 1; }
LOG=$(ci-logs $R build)
echo "$LOG" | grep -qF 'commit message: ok"; echo pwned > injected.txt; echo "' || { echo "the log must show the hostile message as plain text: commit message: <message>"; exit 1; }
echo "$LOG" | grep -q '^injected.txt$' && { echo "injected.txt exists in the workspace: the message was executed as a command"; exit 1; }
exit 0
