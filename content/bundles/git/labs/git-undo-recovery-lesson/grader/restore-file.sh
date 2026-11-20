r=/home/labuser/work/ledger
git -C $r diff --quiet -- ledger.txt && ! grep -q GARBAGE $r/ledger.txt
