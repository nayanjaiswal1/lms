r=/home/labuser/work/big-shallow
[ "$(git -C $r rev-parse --is-shallow-repository 2>/dev/null)" = true ] &&
[ "$(git -C $r rev-list --count HEAD)" = 1 ] &&
[ "$(git -C $r log -1 --format=%s)" = "Big repo commit 5" ]
