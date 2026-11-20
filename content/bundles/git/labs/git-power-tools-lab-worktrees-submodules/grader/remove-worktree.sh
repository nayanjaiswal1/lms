r=/home/labuser/work/shop
[ ! -d /home/labuser/work/shop-hotfix ] &&
[ "$(git -C $r worktree list --porcelain | grep -c '^worktree ')" = 1 ] &&
git -C $r rev-parse -q --verify hotfix/price >/dev/null
