R=shop-api; D=/home/labuser/work/day-46
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
W=$(ls .gitea/workflows/*.yml 2>/dev/null | head -1); [ -n "$W" ] || { echo "no workflow file in .gitea/workflows/"; exit 1; }
python3 - "$W" <<'PY' || exit 1
import sys, yaml
d = yaml.safe_load(open(sys.argv[1]))
jobs = d.get("jobs", {})
def needs(j):
    n = jobs.get(j, {}).get("needs", [])
    return [n] if isinstance(n, str) else list(n)
for j in ("lint", "test", "build"):
    if j not in jobs: print("the workflow needs three jobs named lint, test and build (missing %s)" % j); sys.exit(1)
if "lint" not in needs("test"): print("job test must declare needs: lint"); sys.exit(1)
if "test" not in needs("build"): print("job build must declare needs: test"); sys.exit(1)
PY
J=$(ci-latest $R)
echo "$J" | jq -e '(.runs|length)>=1 and all(.runs[]; .status=="completed")' >/dev/null || { echo "no finished run for the latest commit: push and wait (ci-status shop-api)"; exit 1; }
echo "$J" | jq -e '[.runs[].jobs[]|{(.name):.conclusion}]|add as $c | ($c.lint=="success") and ($c.test!=null) and ($c.build==(if $c.test=="success" then "success" else "skipped" end))' >/dev/null || { echo "expected: lint ran, and build only ran when test passed (build is skipped when test fails). Got: $(echo "$J" | jq -c '[.runs[].jobs[]|{(.name):.conclusion}]|add')"; exit 1; }
echo "$J" | jq -e '[.runs[].jobs[]|{(.name):.}]|add as $j | ($j.test.started_at >= $j.lint.completed_at)' >/dev/null || { echo "test started before lint finished: the stages must run in order"; exit 1; }
for s in lint test build; do
  [ "$(echo "$J" | jq -r --arg s $s '[.runs[].jobs[]|select(.name==$s)][0].conclusion')" = skipped ] && continue
  ci-logs $R $s | grep -q "make $s" || { echo "job $s does not run make $s"; exit 1; }
done
