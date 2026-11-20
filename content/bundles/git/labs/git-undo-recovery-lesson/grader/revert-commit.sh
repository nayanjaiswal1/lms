r=/home/labuser/work/ledger
[ "$(git -C $r log -1 --format=%s)" = 'Revert "Add March entries"' ] &&
! grep -q 'Mar: 90' $r/ledger.txt &&
[ -f $r/april.txt ] &&
git -C $r log --format=%s | grep -qx "Add March entries"
