s=/home/labuser/work/shop
[ -L $s/current-menu ] && [ "$(readlink -f $s/current-menu)" = $s/menu.txt ] &&
[ ! -L $s/backups/menu.hard ] && [ $s/backups/menu.hard -ef $s/menu.txt ]
