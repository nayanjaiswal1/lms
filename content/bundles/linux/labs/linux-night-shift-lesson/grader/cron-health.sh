awk '$6 == "/opt/brewbot/health.sh" && $1 == "*/15" && $2 == "*" && $3 == "*" && $4 == "*" && $5 == "1-5" {ok=1} END {exit !ok}' /home/labuser/work/cron/brewbot.cron &&
grep -q backup.sh /home/labuser/work/cron/brewbot.cron
