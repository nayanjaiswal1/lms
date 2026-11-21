r=/home/labuser/work/config-app
# ORIG_HEAD is only written once a merge was started, so an untouched repository (no merge ever attempted) does not pass.
git -C $r rev-parse -q --verify ORIG_HEAD >/dev/null &&
! git -C $r rev-parse -q --verify MERGE_HEAD >/dev/null &&
[ -z "$(git -C $r status --porcelain)" ] &&
! git -C $r merge-base --is-ancestor feature/log-level HEAD &&
[ "$(cat $r/logging.conf)" = "level=warn" ]
