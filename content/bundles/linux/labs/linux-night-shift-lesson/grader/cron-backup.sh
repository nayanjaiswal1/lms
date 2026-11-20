awk '$6 == "/opt/brewbot/backup.sh" && $1 == "30" && ($2 == "2" || $2 == "02") && $3 == "*" && $4 == "*" && $5 == "*" {ok=1} END {exit !ok}' /home/labuser/work/cron/brewbot.cron
