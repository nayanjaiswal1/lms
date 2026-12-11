set -e
cd /home/labuser/work && mkdir -p answers && B=box && rm -rf $B && mkdir -p $B/etc/sudoers.d $B/opt/scripts $B/home/dev $B/var/www/html $B/root
cat > $B/etc/crontab <<'EOF'
SHELL=/bin/sh
PATH=/usr/local/sbin:/usr/local/bin:/sbin:/bin:/usr/sbin:/usr/bin
# m h dom mon dow user  command
17 *  * * *  root  cd / && run-parts --report /etc/cron.hourly
*/5 * * * *  root  /opt/scripts/backup.sh
30 2  * * *  dev   /home/dev/bin/cleanup.sh
EOF
printf '#!/bin/sh\ntar czf /var/backups/www.tgz /var/www/html\n' > $B/opt/scripts/backup.sh
printf '#!/bin/sh\necho rotate\n' > $B/opt/scripts/rotate.sh
chmod 777 $B/opt/scripts/backup.sh; chmod 755 $B/opt/scripts/rotate.sh
echo 'dev ALL=(root) NOPASSWD: /usr/bin/find' > $B/etc/sudoers.d/dev
cat > $B/home/dev/.bash_history <<'EOF'
cd /var/www/html
git pull
mysql -u shopx -pS3rv3r-R00m-42 shopx_prod
sudo -l
vim config.php
exit
EOF
chmod 644 $B/home/dev/.bash_history
printf '<?php\n$db_user = "shopx";\n$db_pass = "S3rv3r-R00m-42";\n' > $B/var/www/html/config.php
cat > suid-list.txt <<'EOF'
/usr/bin/passwd
/usr/bin/sudo
/usr/bin/mount
/usr/bin/umount
/usr/bin/su
/usr/bin/chsh
/usr/bin/gpasswd
/usr/bin/newgrp
/usr/bin/chfn
/usr/bin/pkexec
/usr/bin/python3.8
/usr/lib/openssh/ssh-keysign
/usr/lib/dbus-1.0/dbus-daemon-launch-helper
EOF
