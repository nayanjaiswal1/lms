cd /home/labuser/work/day-03
awk -F: '$3 >= 1000 && $7 !~ /(nologin|false)$/ && $1 != "nobody" {print $1}' etc-copy/passwd | sort > login-users.txt
