w=/home/labuser/work
want="$(awk '$9 == 500 {print $7}' $w/logbook/access.log 2>/dev/null | sort -u)"
[ -n "$want" ] && [ "$want" = "$(grep -v '^$' $w/answers/500-paths.txt | sort -u)" ]
