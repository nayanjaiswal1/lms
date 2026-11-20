cd /home/labuser/work/day-02
cut -d' ' -f1 access.log | sort | uniq -c | sort -rn | head -3 | awk '{print $2}' > top-ips.txt
