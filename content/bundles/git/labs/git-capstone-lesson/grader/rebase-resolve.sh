r=/home/labuser/work/storefront
[ ! -d $r/.git/rebase-merge ] &&
git -C $r merge-base --is-ancestor origin/main feature/discount-banner &&
[ "$(git -C $r rev-list --count origin/main..feature/discount-banner)" = 3 ] &&
git -C $r show feature/discount-banner:app.sh | grep -qx 'GREETING="Hello, welcome to the store"' &&
git -C $r show feature/discount-banner:app.sh | grep -q '^round()' &&
[ -z "$(git -C $r grep -nE '^(<<<<<<<|=======|>>>>>>>)' feature/discount-banner)" ]
