r=/home/labuser/work/ledger
[ "$(git -C $r log --format=%s -3 | paste -sd,)" = "Add April entries,Add March entries,Add February entries" ] &&
[ "$(git -C $r rev-list --count HEAD)" = 5 ] &&
git -C $r diff --quiet HEAD
