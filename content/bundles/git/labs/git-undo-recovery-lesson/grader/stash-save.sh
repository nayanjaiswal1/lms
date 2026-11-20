r=/home/labuser/work/ledger
git -C $r stash list | grep -q 'wip total' &&
git -C $r diff --quiet HEAD &&
! grep -q 'WIP total' $r/ledger.txt
