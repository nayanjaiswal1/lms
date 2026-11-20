r=/home/labuser/work/shop-release
[ "$(git -C $r cat-file -t v2.0.0 2>/dev/null)" = tag ] &&
[ "$(git -C $r log -1 --format=%s 'v2.0.0^{commit}')" = "SHOP-3: Finish checkout" ] &&
git -C $r tag -n1 v2.0.0 | grep -q 'Release 2.0.0'
