R=pkg-lab; D=/home/labuser/work/day-51
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commits to origin main"; exit 1; }
[ "$(cat VERSION)" = 1.0.1 ] || { echo "VERSION should be 1.0.1"; exit 1; }
git log --format=%H -n 1 -- VERSION >/dev/null
[ "$(git diff --name-only HEAD~1 HEAD)" = "src/README.txt" ] || { echo "the last commit should change only src/README.txt"; exit 1; }
J=$(ci-latest $R)
echo "$J" | jq -e '[.runs[]|select(.path|test("pipeline.yml"))]|length>=1 and all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "no green pipeline.yml run for the latest commit: wait and check ci-status pkg-lab"; exit 1; }
ci-logs $R publish | grep -q "^version 1.0.1 already published$" || { echo "the publish job of the last run must print: version 1.0.1 already published"; exit 1; }
for v in 1.0.0 1.0.1; do
  REL=$(ci-curl -sf http://127.0.0.1:3300/api/v1/repos/student/$R/releases/tags/v$v) || { echo "release v$v is missing"; exit 1; }
  echo "$REL" | jq -e --arg a "app-$v.tar.gz" '[.assets[].name]|index($a)!=null' >/dev/null || { echo "release v$v has no app-$v.tar.gz"; exit 1; }
  n=$(echo "$REL" | jq '.assets|length'); [ "$n" = 2 ] || { echo "release v$v should have exactly 2 assets, it has $n (assets must not be uploaded twice)"; exit 1; }
done
# the v1.0.1 tarball is the one built from the commit the release tag points at, not from the later README change
git fetch -q --tags --force origin; C=$(git rev-parse "v1.0.1^{commit}") || { echo "tag v1.0.1 is missing"; exit 1; }
[ "$C" != "$(git rev-parse HEAD)" ] || { echo "the README commit must come after the release commit"; exit 1; }
U=http://127.0.0.1:3300/api/v1/repos/student/$R; pub=0
for id in $(ci-curl -sf $U/actions/runs | jq -r --arg s "$C" '.workflow_runs[]|select(.head_sha==$s and (.path|test("pipeline.yml")))|.id'); do
  jid=$(ci-curl -sf $U/actions/runs/$id/jobs | jq -r '[.jobs[]|select(.name=="publish")][0].id // empty'); [ -n "$jid" ] || continue
  ci-curl -sf $U/actions/jobs/$jid/logs | grep -q 'version 1\.0\.1 already published$' || pub=1
done
[ $pub = 1 ] || { echo "the pipeline run of the v1.0.1 commit did not publish the release itself: only the later README run may say 'already published'"; exit 1; }
T=$(mktemp -d); trap 'rm -rf $T' EXIT
git clone -q "$D/$R" $T/r && (cd $T/r && git checkout -q $C && ./scripts/package.sh >/dev/null 2>&1)
url=$(ci-curl -sf http://127.0.0.1:3300/api/v1/repos/student/$R/releases/tags/v1.0.1 | jq -r '.assets[]|select(.name=="app-1.0.1.tar.gz")|.browser_download_url')
[ "$(ci-curl -sf "$url" | sha256sum)" = "$(sha256sum < $T/r/dist/app-1.0.1.tar.gz)" ] || { echo "the v1.0.1 asset was replaced: published versions must stay immutable"; exit 1; }
