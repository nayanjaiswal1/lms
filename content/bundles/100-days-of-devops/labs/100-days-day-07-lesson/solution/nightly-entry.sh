(crontab -l 2>/dev/null | grep -v 'backup\.sh'; echo '30 2 * * * /home/labuser/work/day-07/backup.sh >> /home/labuser/work/day-07/backup.log 2>&1') | crontab -
