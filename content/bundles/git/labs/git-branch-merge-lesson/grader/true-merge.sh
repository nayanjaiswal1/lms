r=/home/labuser/work/shop
[ "$(git -C $r rev-parse --abbrev-ref HEAD)" = main ] &&
[ "$(git -C $r log -1 --format=%s)" = "Merge feature/cart" ] &&
[ "$(git -C $r rev-list --parents -n 1 HEAD | wc -w)" = 3 ] &&
git -C $r merge-base --is-ancestor feature/cart HEAD &&
git -C $r merge-base --is-ancestor feature/greeting HEAD &&
[ -f $r/cart.txt ] && [ -f $r/greeting.txt ]
