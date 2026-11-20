r=/home/labuser/work/ledger
git -C $r diff --cached --quiet &&
[ -f $r/secret.txt ] &&
git -C $r ls-files --others --exclude-standard | grep -qx secret.txt
