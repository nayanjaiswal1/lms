r=/home/labuser/work/ledger
[ "$(git -C $r log -1 --format=%s)" = "Add February entries" ] &&
git -C $r diff --quiet HEAD &&
[ ! -f $r/april.txt ] &&
! grep -q 'Mar: 90' $r/ledger.txt
