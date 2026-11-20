r=/home/labuser/work/hello
[ "$(git -C $r diff --cached --name-only)" = README.md ] &&
[ "$(git -C $r diff --name-only)" = main.sh ] &&
git -C $r diff --cached | grep -q '^+Learning git$' &&
git -C $r diff | grep -q '^+echo done$'
