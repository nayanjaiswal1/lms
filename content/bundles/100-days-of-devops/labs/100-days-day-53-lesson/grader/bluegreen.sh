R=deploy-lab; D=/home/labuser/work/day-53
cd $D/$R
[ -x deploy/bluegreen.sh ] || { echo "deploy/bluegreen.sh must exist and be executable"; exit 1; }
[ -z "$(git status --porcelain deploy/bluegreen.sh)" ] || { echo "commit deploy/bluegreen.sh"; exit 1; }
git fetch -q origin; git diff --quiet origin/main -- deploy/bluegreen.sh 2>/dev/null || { echo "push your commit to origin main"; exit 1; }
T=$(mktemp -d); trap 'rm -rf $T' EXIT
mkdir -p $T/deploy; cp deploy/bluegreen.sh $T/deploy/; cp $D/.orig/lib.sh $T/deploy/lib.sh
mkfx() { rm -rf $1/servers $1/releases $1/events.log $1/live $1/live.tmp; mkdir -p $1/releases/v1 $1/releases/v2 $1/releases/v3 $1/servers/blue; echo ok > $1/releases/v1/health; echo fail > $1/releases/v2/health; echo ok > $1/releases/v3/health
  echo ok > $1/servers/blue/health; echo v1 > $1/servers/blue/version; ln -s servers/blue $1/live; }
run() { ROOT=$T timeout 5 bash $T/deploy/bluegreen.sh "$@" >/dev/null 2>&1; }
mkfx $T
run v2; rc=$?
[ $rc = 1 ] || { echo "an unhealthy idle environment must give exit status 1 (got $rc)"; exit 1; }
[ "$(readlink $T/live)" = servers/blue ] || { echo "live must stay on blue when green is unhealthy, it points at $(readlink $T/live)"; exit 1; }
[ "$(cat $T/events.log)" = "$(printf 'deploy green v2\ncheck green')" ] || { echo "expected: deploy green v2, check green. Got: $(tr '\n' ';' < $T/events.log)"; exit 1; }
mkfx $T
run v3; rc=$?
[ $rc = 0 ] || { echo "a healthy deploy must exit 0 (got $rc)"; exit 1; }
[ "$(readlink $T/live)" = servers/green ] || { echo "after a healthy deploy live must point at servers/green, it points at $(readlink $T/live)"; exit 1; }
[ "$(cat $T/servers/blue/version)" = v1 ] && [ "$(cat $T/servers/green/version)" = v3 ] || { echo "blue must keep v1 and green must run v3"; exit 1; }
[ "$(cat $T/events.log)" = "$(printf 'deploy green v3\ncheck green')" ] || { echo "expected: deploy green v3, check green. Got: $(tr '\n' ';' < $T/events.log)"; exit 1; }
[ ! -e $T/live.tmp ] && [ -L $T/live ] || { echo "live must be a symlink and no temporary link may be left behind"; exit 1; }
run rollback; rc=$?
[ $rc = 0 ] && [ "$(readlink $T/live)" = servers/blue ] || { echo "rollback must point live back at servers/blue (exit $rc)"; exit 1; }
[ "$(cat $T/events.log | wc -l)" = 2 ] || { echo "rollback must not deploy or check anything"; exit 1; }
mkfx $T
run rollback; rc=$?
[ $rc = 1 ] && [ "$(readlink $T/live)" = servers/blue ] || { echo "rollback with no previous environment must exit 1 and leave live alone"; exit 1; }
mkfx $T; run v3; run v1; rc=$?
[ $rc = 0 ] && [ "$(readlink $T/live)" = servers/blue ] && [ "$(cat $T/servers/blue/version)" = v1 ] && [ "$(cat $T/servers/green/version)" = v3 ] || { echo "the idle environment alternates: after live moved to green, the next release goes to blue and live moves back (blue v1, green v3)"; exit 1; }
