R=deploy-lab; D=/home/labuser/work/day-53
cd $D/$R
[ -x deploy/rolling.sh ] || { echo "deploy/rolling.sh must exist and be executable"; exit 1; }
[ -z "$(git status --porcelain deploy/rolling.sh)" ] || { echo "commit deploy/rolling.sh"; exit 1; }
git fetch -q origin; git diff --quiet origin/main -- deploy/rolling.sh 2>/dev/null || { echo "push your commit to origin main"; exit 1; }
T=$(mktemp -d); trap 'rm -rf $T' EXIT
mkdir -p $T/deploy; cp deploy/rolling.sh $T/deploy/; cp $D/.orig/lib.sh $T/deploy/lib.sh
mkfx() { rm -rf $1/servers $1/releases $1/events.log; mkdir -p $1/releases/v1 $1/releases/v2 $1/releases/v3; echo ok > $1/releases/v1/health; echo fail > $1/releases/v2/health; echo ok > $1/releases/v3/health
  for s in s1 s2 s3; do mkdir -p $1/servers/$s; echo ok > $1/servers/$s/health; echo v1 > $1/servers/$s/version; done; }
mkfx $T
ROOT=$T timeout 5 bash $T/deploy/rolling.sh v2 s1 s2 s3 >/dev/null 2>&1; rc=$?
[ $rc = 1 ] || { echo "a failing release must end with exit status 1 (got $rc)"; exit 1; }
for s in s1 s2 s3; do [ "$(cat $T/servers/$s/version)" = v1 ] || { echo "after a failed rollout server $s should run v1, it runs $(cat $T/servers/$s/version)"; exit 1; }; done
[ "$(cat $T/events.log)" = "$(printf 'deploy s1 v2\ncheck s1\ndeploy s1 v1')" ] || { echo "unexpected sequence on failure: expected deploy s1 v2, check s1, deploy s1 v1 and nothing else. Got: $(tr '\n' ';' < $T/events.log)"; exit 1; }
mkfx $T
ROOT=$T timeout 5 bash $T/deploy/rolling.sh v3 s1 s2 s3 >/dev/null 2>&1; rc=$?
[ $rc = 0 ] || { echo "a healthy release must end with exit status 0 (got $rc)"; exit 1; }
[ "$(cat $T/events.log)" = "$(printf 'deploy s1 v3\ncheck s1\ndeploy s2 v3\ncheck s2\ndeploy s3 v3\ncheck s3')" ] || { echo "a healthy rollout must update and check one server at a time. Got: $(tr '\n' ';' < $T/events.log)"; exit 1; }
mkfx $T; mkdir -p $T/releases/v0; echo ok > $T/releases/v0/health; echo v0 > $T/servers/s1/version; echo v0 > $T/servers/s2/version
ROOT=$T timeout 5 bash $T/deploy/rolling.sh v2 s2 s1 >/dev/null 2>&1; rc=$?
[ $rc = 1 ] && [ "$(cat $T/servers/s2/version)" = v0 ] && [ "$(cat $T/servers/s1/version)" = v0 ] && [ "$(cat $T/events.log)" = "$(printf 'deploy s2 v2\ncheck s2\ndeploy s2 v0')" ] || { echo "a rollback must put back the version the server ran before (v0 here) and keep the order given. Got: $(tr '\n' ';' < $T/events.log), exit $rc"; exit 1; }
