r=/home/labuser/work/shop
[ "$(git -C $r rev-parse --abbrev-ref HEAD)" = main ] &&
[ "$(git -C $r rev-parse main)" = "$(git -C $r rev-parse feature/greeting)" ] &&
[ "$(git -C $r rev-list --merges --count main)" = 0 ] &&
[ "$(git -C $r rev-list --count main)" = 4 ]
