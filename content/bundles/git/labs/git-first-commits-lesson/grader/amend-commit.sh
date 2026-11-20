r=/home/labuser/work/hello
[ "$(git -C $r rev-list --count HEAD)" = 3 ] &&
[ "$(git -C $r log -1 --format=%s)" = "Update README and script" ] &&
git -C $r show --name-only --format= HEAD | grep -qx README.md &&
git -C $r show --name-only --format= HEAD | grep -qx main.sh &&
[ -z "$(git -C $r status --porcelain)" ]
