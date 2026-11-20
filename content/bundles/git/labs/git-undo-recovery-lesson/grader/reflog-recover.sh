r=/home/labuser/work/ledger
[ "$(git -C $r log -1 --format=%s)" = "Add April entries" ] &&
[ -f $r/april.txt ] &&
git -C $r log --format=%s | grep -qx "Add March entries" &&
git -C $r diff --quiet HEAD
