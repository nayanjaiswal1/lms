r=/home/labuser/work/hello
[ "$(git -C $r rev-list --count HEAD)" = 1 ] &&
[ "$(git -C $r log -1 --format=%s)" = "Add README" ] &&
[ "$(git -C $r log -1 --format=%an)" = "Ada Student" ] &&
[ "$(git -C $r show HEAD:README.md)" = "# Hello" ] &&
[ -z "$(git -C $r status --porcelain)" ]
