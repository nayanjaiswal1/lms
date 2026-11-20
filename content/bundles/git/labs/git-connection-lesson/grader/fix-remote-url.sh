r=/home/labuser/work/onboarding
[ "$(git -C $r remote get-url origin)" = /home/labuser/srv/git/team.git ] &&
git -C $r ls-remote origin >/dev/null 2>&1
