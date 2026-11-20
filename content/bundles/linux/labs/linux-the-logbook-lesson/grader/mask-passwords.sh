w=/home/labuser/work/logbook
[ -f $w/app-clean.log ] &&
[ "$(wc -l < $w/app-clean.log)" = "$(wc -l < $w/app.log)" ] &&
! grep -q 'password=[^*]' $w/app-clean.log &&
[ "$(grep -c 'password=\*\*\*' $w/app-clean.log)" = "$(grep -c 'password=' $w/app.log)" ] &&
grep -q 'password=s3cret' $w/app.log
