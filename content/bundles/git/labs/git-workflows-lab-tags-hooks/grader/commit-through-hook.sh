r=/home/labuser/work/shop-release
[ "$(git -C $r log -1 --format=%s)" = "SHOP-7: Add commit-msg hook" ] &&
[ "$(git -C $r ls-tree HEAD .githooks/commit-msg | cut -d' ' -f1)" = 100755 ] &&
[ -z "$(git -C $r status --porcelain)" ]
