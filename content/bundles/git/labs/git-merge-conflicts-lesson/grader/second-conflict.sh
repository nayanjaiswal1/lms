r=/home/labuser/work/config-app
git -C $r rev-parse -q --verify MERGE_HEAD >/dev/null &&
[ "$(git -C $r rev-parse MERGE_HEAD)" = "$(git -C $r rev-parse feature/log-level)" ] &&
git -C $r ls-files -u | grep -q logging.conf
