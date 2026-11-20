r=/home/labuser/work/fixit
[ "$(git -C $r log -1 --format=%s main)" = "Stop tracking .env" ] &&
! git -C $r cat-file -e main:.env 2>/dev/null &&
git -C $r show main:.gitignore | grep -qx '.env' &&
[ -f $r/.env ] && git -C $r check-ignore -q .env
