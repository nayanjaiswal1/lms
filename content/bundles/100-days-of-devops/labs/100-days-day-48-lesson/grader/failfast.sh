R=matrix-lab; D=/home/labuser/work/day-48
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
python3 - <<'PY' || exit 1
import yaml, sys
d = yaml.safe_load(open(".gitea/workflows/matrix.yml"))
if (d["jobs"]["test"].get("strategy") or {}).get("fail-fast") is not False: print("set strategy.fail-fast: false"); sys.exit(1)
PY
git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] && git diff --quiet HEAD -- .gitea/workflows/matrix.yml || { echo "commit and push the change to origin main: the check reads the run of the pushed commit"; exit 1; }
J=$(ci-latest $R)
echo "$J" | jq -e '[.runs[]|select(.path|test("matrix.yml"))]|length>=1 and all(.[]; .status=="completed")' >/dev/null || { echo "no finished matrix.yml run for the latest commit: push and wait (ci-status matrix-lab)"; exit 1; }
echo "$J" | jq -e '[.runs[]|select(.path|test("matrix.yml"))|.jobs[]|{(.name):.conclusion}]|add as $c | ($c|length)==6 and ($c["test (strict, Asia/Kolkata)"]=="failure") and ([$c[]|select(.=="success")]|length)==5' >/dev/null || { echo "expected 5 successes and only test (strict, Asia/Kolkata) failed. Got: $(echo "$J" | jq -c '[.runs[]|select(.path|test("matrix.yml"))|.jobs[]|{(.name):.conclusion}]|add')"; exit 1; }
