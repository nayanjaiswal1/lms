cd /home/labuser/work
awk '{print $1}' logbook/access.log | sort | uniq -c | sort -rn | head -1 | awk '{print $2}' > answers/top-ip.txt
