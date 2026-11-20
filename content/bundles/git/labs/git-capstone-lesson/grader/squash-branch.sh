r=/home/labuser/work/storefront
[ ! -d $r/.git/rebase-merge ] &&
[ "$(git -C $r rev-list --count origin/main..feature/discount-banner)" = 1 ] &&
[ "$(git -C $r log feature/discount-banner -1 --format=%s)" = "Add discount banner" ] &&
git -C $r show feature/discount-banner:banner.txt >/dev/null &&
git -C $r show feature/discount-banner:app.sh | grep -qx 'GREETING="Hello, welcome to the store"'
