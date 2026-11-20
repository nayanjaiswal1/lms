r=/home/labuser/work/hello
[ "$(git -C $r log -1 --format=%s)" = "Add main script and gitignore" ] &&
git -C $r ls-files --error-unmatch main.sh .gitignore >/dev/null &&
[ -f $r/app.log ] && [ -f $r/build/out.txt ] &&
git -C $r check-ignore -q app.log && git -C $r check-ignore -q build/out.txt &&
[ -z "$(git -C $r ls-files | grep -E 'app.log|build/')" ] &&
[ -z "$(git -C $r status --porcelain)" ]
