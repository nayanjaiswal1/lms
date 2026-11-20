r=/home/labuser/work/shop
[ "$(git -C $r log -1 --format=%s hotfix/price)" = "Fix price rounding" ] &&
[ "$(git -C $r show hotfix/price:price.txt)" = "price=9.99" ] &&
[ "$(git -C $r rev-parse --abbrev-ref HEAD)" = feature/coupons ] &&
grep -qx 'half-finished coupon rules' $r/coupons.txt
