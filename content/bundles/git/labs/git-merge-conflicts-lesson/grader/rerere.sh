r=/home/labuser/work/config-app
[ "$(git -C $r config --get rerere.enabled)" = true ] &&
ls $r/.git/rr-cache/*/postimage >/dev/null 2>&1 &&
[ "$(git -C $r rev-list --parents -n 1 HEAD | wc -w)" = 3 ] &&
git -C $r merge-base --is-ancestor feature/log-level HEAD &&
[ "$(git -C $r show HEAD:logging.conf)" = "level=warn" ] &&
[ -z "$(git -C $r status --porcelain)" ]
