cd /home/labuser/work
awk '$9 == 500 {print $7}' logbook/access.log | sort -u > answers/500-paths.txt
