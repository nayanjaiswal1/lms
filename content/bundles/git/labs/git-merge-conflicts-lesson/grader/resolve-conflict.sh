r=/home/labuser/work/config-app
git -C $r rev-parse -q --verify MERGE_HEAD >/dev/null &&
[ -z "$(git -C $r ls-files -u)" ] &&
! grep -qE '^(<<<<<<<|=======|>>>>>>>)' $r/app.conf &&
git -C $r show :app.conf | grep -qx 'timeout=60' &&
git -C $r show :app.conf | grep -qx 'retries=3' &&
! git -C $r show :app.conf | grep -q 'timeout=45'
