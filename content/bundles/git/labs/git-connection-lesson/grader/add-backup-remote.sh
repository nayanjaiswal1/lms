r=/home/labuser/work/onboarding
[ "$(git -C $r remote get-url backup)" = /home/labuser/srv/git/backup.git ] &&
[ "$(git --git-dir=/home/labuser/srv/git/backup.git rev-parse main)" = "$(git -C $r rev-parse main)" ]
