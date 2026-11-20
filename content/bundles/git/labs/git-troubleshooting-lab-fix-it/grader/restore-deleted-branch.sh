r=/home/labuser/work/fixit
[ "$(git -C $r log -1 --format=%s feature/export 2>/dev/null)" = "Add CSV export" ] &&
[ "$(git -C $r show feature/export:export.csv | head -1)" = "id,total" ]
