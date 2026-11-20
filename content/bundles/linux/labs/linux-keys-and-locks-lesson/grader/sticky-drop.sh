d=/home/labuser/work/keys/drop
[ -d $d ] && [ "$(stat -c %a $d)" = 1777 ]
