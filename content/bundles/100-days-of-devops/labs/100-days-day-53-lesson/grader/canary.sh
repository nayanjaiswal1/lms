R=deploy-lab; D=/home/labuser/work/day-53
cd $D/$R
[ -x deploy/canary.sh ] || { echo "deploy/canary.sh must exist and be executable"; exit 1; }
[ -z "$(git status --porcelain deploy/canary.sh)" ] || { echo "commit deploy/canary.sh"; exit 1; }
git fetch -q origin; git diff --quiet origin/main -- deploy/canary.sh 2>/dev/null || { echo "push your commit to origin main"; exit 1; }
T=$(mktemp -d); trap 'rm -rf $T' EXIT
mkdir -p $T/deploy; cp deploy/canary.sh $T/deploy/; cp $D/.orig/lib.sh $T/deploy/lib.sh
mkfx() { rm -rf $1/servers $1/releases $1/events.log $1/weights $1/weights.log $1/metrics; mkdir -p $1/releases/v1 $1/releases/v3 $1/servers/stable $1/metrics; echo ok > $1/releases/v1/health; echo ok > $1/releases/v3/health
  echo ok > $1/servers/stable/health; echo v1 > $1/servers/stable/version; printf 'stable=100\ncanary=0\n' > $1/weights
  echo 0.4 > $1/metrics/error_rate_10; echo 0.9 > $1/metrics/error_rate_50; echo 1.2 > $1/metrics/error_rate_100; }
mkfx $T
ROOT=$T timeout 5 bash $T/deploy/canary.sh v3 >/dev/null 2>&1; rc=$?
[ $rc = 0 ] || { echo "a healthy canary must end with exit status 0 (got $rc)"; exit 1; }
[ "$(cat $T/weights.log)" = "$(printf 'canary=10\ncanary=50\ncanary=100\npromote')" ] || { echo "weights.log for a good release should be canary=10, canary=50, canary=100, promote. Got: $(tr '\n' ';' < $T/weights.log)"; exit 1; }
[ "$(cat $T/servers/stable/version)" = v3 ] || { echo "after promotion the stable server must run v3"; exit 1; }
[ "$(cat $T/weights)" = "$(printf 'stable=100\ncanary=0')" ] || { echo "after promotion weights must be stable=100 and canary=0"; exit 1; }
mkfx $T; echo 7.5 > $T/metrics/error_rate_50
ROOT=$T timeout 5 bash $T/deploy/canary.sh v3 >/dev/null 2>&1; rc=$?
[ $rc = 1 ] || { echo "errors above 2 percent must end with exit status 1 (got $rc)"; exit 1; }
[ "$(cat $T/weights.log)" = "$(printf 'canary=10\ncanary=50\ncanary=0')" ] || { echo "when the 50 percent step is bad, weights.log should be canary=10, canary=50, canary=0. Got: $(tr '\n' ';' < $T/weights.log)"; exit 1; }
[ "$(cat $T/weights)" = "$(printf 'stable=100\ncanary=0')" ] && [ "$(cat $T/servers/stable/version)" = v1 ] || { echo "an aborted canary must leave stable=100, canary=0 and the stable server on v1"; exit 1; }
mkfx $T; echo 2 > $T/metrics/error_rate_10; echo 2.01 > $T/metrics/error_rate_100
ROOT=$T timeout 5 bash $T/deploy/canary.sh v3 >/dev/null 2>&1; rc=$?
[ $rc = 1 ] && [ "$(cat $T/weights.log)" = "$(printf 'canary=10\ncanary=50\ncanary=100\ncanary=0')" ] || { echo "2 is acceptable, 2.01 is not (compare as numbers). Got: $(tr '\n' ';' < $T/weights.log), exit $rc"; exit 1; }
mkfx $T; echo 5 > $T/metrics/error_rate_10
ROOT=$T timeout 5 bash $T/deploy/canary.sh v3 >/dev/null 2>&1; rc=$?
[ $rc = 1 ] && [ "$(cat $T/weights.log)" = "$(printf 'canary=10\ncanary=0')" ] && [ "$(cat $T/servers/stable/version)" = v1 ] || { echo "a bad first step (10 percent) must abort at once: weights.log canary=10, canary=0. Got: $(tr '\n' ';' < $T/weights.log), exit $rc"; exit 1; }
