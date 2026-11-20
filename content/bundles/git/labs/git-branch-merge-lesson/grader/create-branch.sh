r=/home/labuser/work/shop
[ "$(git -C $r log feature/greeting -1 --format=%s)" = "Add greeting" ] &&
[ "$(git -C $r rev-list --count main)" = 3 ] &&
[ "$(git -C $r rev-list --count main..feature/greeting)" = 1 ]
