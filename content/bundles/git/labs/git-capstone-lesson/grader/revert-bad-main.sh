o=/home/labuser/srv/git/storefront.git
git --git-dir=$o log main --format=%s | grep -qx 'Revert "Switch to experimental rounding"' &&
git --git-dir=$o log main --format=%s | grep -qx 'Switch to experimental rounding' &&
[ "$(git --git-dir=$o rev-parse main)" = "$(git -C /home/labuser/work/storefront rev-parse main)" ] &&
d=$(mktemp -d) && git --git-dir=$o archive main | tar -x -C $d && (cd $d && sh check.sh | grep -qx OK)
