cd /home/labuser/work/day-04
find bin-audit -type f -perm -4000 -printf '%f\n' > suid.txt
