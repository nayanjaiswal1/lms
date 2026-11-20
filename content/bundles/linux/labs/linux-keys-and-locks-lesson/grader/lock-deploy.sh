f=/home/labuser/work/keys/deploy.sh
[ -f $f ] && [ "$(stat -c %a $f)" = 740 ] && [ "$(stat -c %U $f)" = labuser ]
