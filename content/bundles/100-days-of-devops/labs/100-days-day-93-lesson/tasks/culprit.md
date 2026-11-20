`svc/` is the git repository of the service configuration and `deploy.log` shows when each commit went to production. Find the commit that caused the outage and the failure mode that `app.log` shows.

Write `/home/labuser/work/day-93/culprit.txt` with two lines: the commit hash (at least 7 characters), and `cause=` followed by one of `pool_exhausted`, `disk_full`, `dns_failure`, `bad_certificate`.

Do not choose a commit because of its message: one deploy was only noise, and one came after the outage had already started.
