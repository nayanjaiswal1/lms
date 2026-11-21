r=/home/labuser/work/shop-release
want="$(git -C $r rev-parse v2.0.0)"
[ -n "$want" ] && [ "$(git --git-dir=/home/labuser/srv/git/shop-release.git rev-parse -q --verify refs/tags/v2.0.0)" = "$want" ]
