R=shop-api; D=/home/labuser/work/day-46
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
diff -r tests $D/.orig/tests >/dev/null 2>&1 || { echo "tests/ was changed: fix the code, never the tests"; exit 1; }
[ -z "$(git status --porcelain)" ] || { echo "uncommitted changes: commit and push to main"; exit 1; }
git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commit to origin main"; exit 1; }
J=$(ci-latest $R)
echo "$J" | jq -e '(.runs|length)>=1 and all(.runs[]; .status=="completed")' >/dev/null || { echo "the run for the latest commit is not finished: wait and check again (ci-status shop-api)"; exit 1; }
echo "$J" | jq -e '[.runs[].jobs[]|{(.name):.conclusion}]|add as $c | $c.lint=="success" and $c.test=="success" and $c.build=="success"' >/dev/null || { echo "the pipeline is not green yet. Got: $(echo "$J" | jq -c '[.runs[].jobs[]|{(.name):.conclusion}]|add')"; exit 1; }
ci-logs $R test | grep -q "PASS with_tax 1000" || { echo "the test job must run the real tests"; exit 1; }
[ "$(bash -c 'source src/price.sh; with_tax 1000')" = 1080 ] || { echo "with_tax 1000 should be 1080"; exit 1; }
