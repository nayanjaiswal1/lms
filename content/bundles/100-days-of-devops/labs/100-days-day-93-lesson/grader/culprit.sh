cd /home/labuser/work/day-93 || exit 1
[ -f culprit.txt ] || { echo "culprit.txt not found"; exit 1; }
truth=$(git -C svc log -G'^pool_size: 2$' --format=%H --reverse -- config.yaml | head -1)
[ -n "$truth" ] || { echo "cannot find the culprit in svc/ (was the history rewritten?)"; exit 1; }
got=$(sed -n 1p culprit.txt | tr -d '[:space:]')
case "$got" in *[!0-9a-f]*|"") echo "line 1 of culprit.txt must be a commit hash"; exit 1;; esac
[ ${#got} -ge 7 ] || { echo "the hash needs at least 7 characters"; exit 1; }
case "$truth" in "$got"*) ;; *) echo "that commit is not the one that started the outage"; exit 1;; esac
grep -qx 'cause=pool_exhausted' culprit.txt || { echo "line 2 must be cause=<one of: pool_exhausted, disk_full, dns_failure, bad_certificate>, matching what app.log shows"; exit 1; }
