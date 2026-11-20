r=/home/labuser/work/config-app
! git -C $r rev-parse -q --verify MERGE_HEAD >/dev/null &&
[ "$(git -C $r rev-list --parents -n 1 HEAD | wc -w)" = 3 ] &&
git -C $r log -1 --format=%s | grep -q '^Merge' &&
git -C $r merge-base --is-ancestor feature/timeout HEAD &&
[ -z "$(git -C $r grep -nE '^(<<<<<<<|>>>>>>>)' HEAD)" ] &&
git -C $r show HEAD:app.conf | grep -qx 'timeout=60' &&
[ -z "$(git -C $r status --porcelain)" ]
