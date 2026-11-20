r=/home/labuser/work/app
[ "$(git -C $r remote get-url origin)" = /home/labuser/srv/git/origin.git ] &&
[ "$(git -C $r symbolic-ref HEAD)" = refs/heads/main ] &&
[ "$(git -C $r rev-list --count HEAD)" = 3 ]
