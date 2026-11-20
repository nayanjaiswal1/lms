r=/home/labuser/work/notes
[ "$(git -C $r rev-list --count main)" = 2 ] &&
[ "$(git -C $r rev-list --count experiment)" = 3 ] &&
[ "$(git -C $r log -1 --format=%s experiment)" = "Try a bold rewrite" ] &&
[ "$(git -C $r show main:summary.txt)" = "TODO: write summary" ]
