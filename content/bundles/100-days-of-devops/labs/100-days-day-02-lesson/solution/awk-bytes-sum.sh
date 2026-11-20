cd /home/labuser/work/day-02
awk '$9 == 200 { s += $10 } END { print s + 0 }' access.log > bytes.txt