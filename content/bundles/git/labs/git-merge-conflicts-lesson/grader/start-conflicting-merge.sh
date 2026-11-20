r=/home/labuser/work/config-app
git -C $r rev-parse -q --verify MERGE_HEAD >/dev/null &&
[ "$(git -C $r rev-parse MERGE_HEAD)" = "$(git -C $r rev-parse feature/timeout)" ] &&
git -C $r ls-files -u | grep -q app.conf &&
grep -q '^<<<<<<<' $r/app.conf
