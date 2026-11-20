a=/home/labuser/work/audit
diff <(find $a -type f -perm -4000 | sort) <(grep -v '^$' /home/labuser/work/answers/suid.txt | sort) >/dev/null
