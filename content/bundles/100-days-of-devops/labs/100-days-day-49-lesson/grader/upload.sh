R=report-lab
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
J=$(ci-latest $R)
echo "$J" | jq -e '[.runs[]|select(.path|test("ci.yml"))]|length>=1 and all(.[]; .status=="completed")' >/dev/null || { echo "no finished ci.yml run for the latest commit: push and wait (ci-status report-lab)"; exit 1; }
echo "$J" | jq -e '[.runs[]|select(.path|test("ci.yml"))|.jobs[]|select(.name=="test")]|length>=1 and all(.[]; .conclusion=="failure")' >/dev/null || { echo "job test should run the failing unit suite and end red"; exit 1; }
RID=$(echo "$J" | jq -r '[.runs[]|select(.path|test("ci.yml"))][0].id')
F=$HOME/.ci/artifacts/$RID/test-report/unit.xml
[ -f "$F" ] || { echo "artifact test-report with unit.xml was not uploaded for this run (it must also upload after a failing step)"; exit 1; }
grep -q '<failure message="division by zero"' "$F" || { echo "the uploaded unit.xml is not the real report"; exit 1; }
ci-logs $R test | grep -q "^unit: 3 tests, 1 failed$" || { echo "the test step must really run ./tests/run.sh unit in the job (its output is missing from the log)"; exit 1; }
