D=/home/labuser/work/day-01
find $D/logs-copy -type f -name '*.log' -size +1k -mtime +30 > $D/old-logs.txt
