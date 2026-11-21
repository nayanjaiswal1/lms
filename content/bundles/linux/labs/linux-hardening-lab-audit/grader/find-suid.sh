a=/home/labuser/work/audit
want="$(find $a -type f -perm -4000 2>/dev/null | sort)"
[ -n "$want" ] && [ "$want" = "$(grep -v '^$' /home/labuser/work/answers/suid.txt | sort)" ]
