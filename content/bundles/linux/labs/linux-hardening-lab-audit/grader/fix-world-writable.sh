a=/home/labuser/work/audit
[ -z "$(find $a -perm -o+w)" ] &&
[ "$(stat -c %a $a/tools/check.sh)" = 775 ] &&
[ "$(stat -c %a $a/srv/uploads)" = 775 ] &&
[ "$(stat -c %a $a/srv/www/index.html)" = 664 ] &&
[ "$(stat -c %a $a/tools/rotate.sh)" = 755 ]
