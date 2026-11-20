r=/home/labuser/work/ledger
[ "$(git -C $r log -1 --format=%s)" = 'Revert "Merge feature/bonus"' ] &&
[ "$(git -C $r rev-list --parents -n 1 HEAD | wc -w)" = 2 ] &&
[ ! -f $r/bonus.txt ] &&
git -C $r merge-base --is-ancestor feature/bonus HEAD
