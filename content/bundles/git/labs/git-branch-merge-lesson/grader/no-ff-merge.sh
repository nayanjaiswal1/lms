r=/home/labuser/work/shop
[ "$(git -C $r log -1 --format=%s)" = "Merge feature/footer" ] &&
[ "$(git -C $r rev-list --parents -n 1 HEAD | wc -w)" = 3 ] &&
[ "$(git -C $r log HEAD^2 -1 --format=%s)" = "Add footer" ] &&
[ "$(git -C $r log HEAD^1 -1 --format=%s)" = "Merge feature/cart" ]
