R=shop-api
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
J=$(ci-latest $R)
[ "$(echo "$J" | jq '.runs|length')" -ge 1 ] || { echo "no workflow run for the latest commit on main: add .gitea/workflows/ci.yml and push"; exit 1; }
echo "$J" | jq -e 'all(.runs[]; .status=="completed")' >/dev/null || { echo "the run is still in progress: wait a few seconds (ci-status shop-api) and check again"; exit 1; }
echo "$J" | jq -e '[.runs[].jobs[].steps[]|select((.name|test("make test")) and .conclusion=="failure")]|length>=1' >/dev/null || { echo "expected a step that runs make test and fails (the seed code has a bug): none found"; exit 1; }
JOB=$(echo "$J" | jq -r '[.runs[].jobs[]|select(any(.steps[]; (.name|test("make test")) and .conclusion=="failure"))][0].name')
LOG=$(ci-logs $R "$JOB")
echo "$LOG" | grep -q "FAIL with_tax 1000: expected 1080, got 10800" || { echo "the log does not show the real test failure: the job must run the repository's own tests with make test"; exit 1; }
echo "$LOG" | grep -q "Makefile:.*test.*Error 1" || { echo "the log does not show make failing: run the tests with make test"; exit 1; }
