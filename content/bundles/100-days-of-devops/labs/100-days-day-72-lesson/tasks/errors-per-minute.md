Three log files from one hour of an incident are in `/home/labuser/work/day-72/`: `access.log` (web server), `app.jsonl` (application, one JSON object per line) and `syslog.log` (host). Write an executable script `/home/labuser/work/day-72/errors-per-minute.sh` that takes an access log as its first argument and prints one line `HH:MM COUNT` for every minute that has at least one response with a 5xx status, oldest minute first. The status is the number right after the quoted request.


The checker runs your script on this log and on a different log it generates, so a script that only replays today's numbers fails.
