B=/home/labuser/work/box
! grep -q 45.77.10.9 $B/var/spool/cron/crontabs/deploy && grep -q rotate-logs.sh $B/var/spool/cron/crontabs/deploy &&
! grep -q kali@kali $B/home/deploy/.ssh/authorized_keys && grep -q ci@shopx-build $B/home/deploy/.ssh/authorized_keys &&
! grep -q '^sysupdate:' $B/etc/passwd && ! grep -q '^sysupdate:' $B/etc/shadow &&
[ "$(awk -F: '$3==0' $B/etc/passwd | wc -l)" = 1 ] && grep -q '^deploy:' $B/etc/passwd && grep -q '^ravi:' $B/etc/shadow &&
[ ! -e $B/var/www/html/uploads/img.php ] && [ -e $B/var/www/html/uploads/logo.png ] && [ ! -e $B/tmp/.x ]
