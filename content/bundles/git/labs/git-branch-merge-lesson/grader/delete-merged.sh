r=/home/labuser/work/shop
[ "$(git -C $r for-each-ref --format='%(refname:short)' refs/heads)" = main ] &&
git -C $r log --format=%s | grep -qx "Add footer" &&
git -C $r log --format=%s | grep -qx "Add cart totals"
