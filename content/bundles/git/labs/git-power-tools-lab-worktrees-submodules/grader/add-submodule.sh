r=/home/labuser/work/shop
[ "$(git -C $r log -1 --format=%s)" = "Add ui-lib submodule" ] &&
[ "$(git -C $r ls-tree HEAD vendor/ui-lib | cut -d' ' -f1-2)" = "160000 commit" ] &&
[ "$(git -C $r ls-tree HEAD vendor/ui-lib | cut -f1 | cut -d' ' -f3)" = "$(git --git-dir=/home/labuser/srv/git/ui-lib.git rev-parse main)" ] &&
git -C $r show HEAD:.gitmodules | grep -q 'url = /home/labuser/srv/git/ui-lib.git'
