R=site-docs; D=/home/labuser/work/day-47
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
python3 - <<'PY' || exit 1
import yaml, glob, sys
fs = [f for f in glob.glob(".gitea/workflows/*.yml")]
if not fs: print("no workflow file in .gitea/workflows/"); sys.exit(1)
ok = False
for f in fs:
    d = yaml.safe_load(open(f)); on = d.get(True, d.get("on", {}))
    push = on.get("push") if isinstance(on, dict) else None
    if isinstance(push, dict) and "check-docs" in (d.get("jobs") or {}):
        br = push.get("branches", []); pa = push.get("paths", [])
        if br == ["main"] or br == "main":
            if any(p.startswith("docs/") for p in ([pa] if isinstance(pa, str) else pa)): ok = True
if not ok: print("expected on.push with branches: [main], a paths filter for docs/** and a job named check-docs"); sys.exit(1)
PY
git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commits to origin main"; exit 1; }
SEED=$(cat $D/.orig/seed-sha)
RUNS=$(ci-curl -sf http://127.0.0.1:3300/api/v1/repos/student/$R/actions/runs | jq -r '.workflow_runs[]|select(.status=="completed")|.head_sha' | sort -u)
docs=0; src=0
for c in $(git rev-list --reverse $SEED..HEAD); do
  files=$(git diff-tree --no-commit-id --name-only -r $c)
  if echo "$files" | grep -q '^docs/' ; then
    echo "$RUNS" | grep -q "^$c$" || { echo "commit ${c:0:7} changed docs/ but has no finished run"; exit 1; }
    docs=1
  elif [ -n "$files" ] && ! echo "$files" | grep -q '^\.gitea/'; then
    echo "$RUNS" | grep -q "^$c$" && { echo "commit ${c:0:7} did not touch docs/ but the workflow ran: the paths filter is missing or too wide"; exit 1; }
    src=1
  fi
done
[ $docs = 1 ] || { echo "no commit that changes docs/ after the workflow was added"; exit 1; }
[ $src = 1 ] || { echo "no commit that changes only source files after the workflow was added"; exit 1; }
