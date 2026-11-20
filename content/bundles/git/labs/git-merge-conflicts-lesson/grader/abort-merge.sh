r=/home/labuser/work/config-app
! git -C $r rev-parse -q --verify MERGE_HEAD >/dev/null &&
[ -z "$(git -C $r status --porcelain)" ] &&
! git -C $r merge-base --is-ancestor feature/log-level HEAD &&
[ "$(cat $r/logging.conf)" = "level=warn" ]
