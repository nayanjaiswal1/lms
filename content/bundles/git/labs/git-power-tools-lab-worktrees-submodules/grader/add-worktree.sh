r=/home/labuser/work/shop
l=$(git -C $r worktree list --porcelain)
echo "$l" | grep -qx 'worktree /home/labuser/work/shop-hotfix' &&
echo "$l" | grep -qx 'branch refs/heads/hotfix/price' &&
[ "$(git -C /home/labuser/work/shop-hotfix rev-parse HEAD)" = "$(git -C $r rev-parse main)" ] &&
! git -C $r diff --quiet -- coupons.txt
