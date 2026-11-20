r=/home/labuser/work/ledger
[ "$(git -C $r log -1 --format=%s)" = "Merge feature/bonus" ] &&
[ "$(git -C $r rev-list --parents -n 1 HEAD | wc -w)" = 3 ] &&
[ -f $r/bonus.txt ]
