r=/home/labuser/work/app
[ "$(git -C $r rev-list --count origin/main..main)" = 1 ] &&
[ "$(git -C $r log main -1 --format=%s)" = "Add notes.txt" ] &&
[ "$(git -C $r rev-list --count main..origin/main)" = 0 ]
