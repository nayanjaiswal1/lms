r=/home/labuser/work/ledger
[ "$(git -C $r log -1 --format=%s)" = "Add February entries" ] &&
git -C $r diff --cached --quiet &&
! git -C $r diff --quiet -- ledger.txt &&
grep -qx 'Mar: 90' $r/ledger.txt &&
[ "$(git -C $r reflog | grep -c 'reset: moving to')" -ge 2 ]
