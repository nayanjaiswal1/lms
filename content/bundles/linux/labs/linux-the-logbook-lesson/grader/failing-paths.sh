w=/home/labuser/work
diff <(awk '$9 == 500 {print $7}' $w/logbook/access.log | sort -u) <(grep -v '^$' $w/answers/500-paths.txt) >/dev/null
