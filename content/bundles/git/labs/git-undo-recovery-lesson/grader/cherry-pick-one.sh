r=/home/labuser/work/ledger
[ "$(git -C $r log -1 --format=%s)" = "Add audit summary" ] &&
[ "$(git -C $r log -1 --format=%an)" = "Priya Auditor" ] &&
[ -f $r/summary.txt ] && [ ! -f $r/auditlog.txt ] &&
[ "$(git -C $r rev-parse HEAD)" != "$(git -C $r rev-parse feature/audit)" ]
