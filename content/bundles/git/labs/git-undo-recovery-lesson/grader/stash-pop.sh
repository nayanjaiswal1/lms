r=/home/labuser/work/ledger
[ -z "$(git -C $r stash list)" ] &&
grep -qx 'WIP total' $r/ledger.txt
