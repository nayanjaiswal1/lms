R=matrix-lab; D=/home/labuser/work/day-48
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
sed -E 's/(^|[[:space:]])#.*//' .gitea/workflows/cache.yml 2>/dev/null | grep -q "hashFiles('deps.lock')" || { echo "the cache key must use hashFiles('deps.lock') in .gitea/workflows/cache.yml"; exit 1; }
git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commits to origin main"; exit 1; }
U=http://127.0.0.1:3300/api/v1/repos/student/$R
miss=0; hit=0; part=0
for id in $(ci-curl -sf $U/actions/runs | jq -r '.workflow_runs[]|select((.path|test("cache.yml")) and .status=="completed" and .conclusion=="success")|.id'); do
  jid=$(ci-curl -sf $U/actions/runs/$id/jobs | jq -r '[.jobs[]|select(.name=="deps")][0].id // empty'); [ -n "$jid" ] || continue
  L=$(ci-curl -sf $U/actions/jobs/$jid/logs)
  if echo "$L" | grep -q "Cache not found" && echo "$L" | grep -q "^[0-9TZ:.-]* downloading dependencies" && echo "$L" | grep -q "Cache saved with key"; then miss=1; fi
  if echo "$L" | grep -q "Cache hit occurred on the primary key" && ! echo "$L" | grep -q "downloading dependencies"; then hit=1; fi
  if echo "$L" | grep -q "Cache restored from key: deps-" && echo "$L" | grep -q "downloading dependencies" && echo "$L" | grep -q "Cache saved with key"; then part=1; fi
done
[ $miss = 1 ] || { echo "no run with a cache miss that installs and saves (the first run of the workflow)"; exit 1; }
[ $hit = 1 ] || { echo "no run where the exact key hit and install was skipped: push a commit that only changes README.md"; exit 1; }
[ $part = 1 ] || { echo "no run that restored an older cache through restore-keys and then installed: push a commit that changes deps.lock"; exit 1; }
