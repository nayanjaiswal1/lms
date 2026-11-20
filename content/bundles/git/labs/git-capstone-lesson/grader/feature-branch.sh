r=/home/labuser/work/storefront
[ "$(git -C $r rev-list --count origin/main..feature/discount-banner)" = 3 ] &&
git -C $r show feature/discount-banner:banner.txt >/dev/null &&
git -C $r show feature/discount-banner:app.sh | grep -qx 'GREETING="Welcome to the store"'
