r=/home/labuser/work/ledger
[ "$(git -C $r log -1 --format=%s)" = "Add March entries" ] &&
[ "$(git -C $r rev-list --count HEAD)" = 4 ] &&
git -C $r diff --quiet HEAD &&
git -C $r reflog | grep -q 'reset: moving to'
