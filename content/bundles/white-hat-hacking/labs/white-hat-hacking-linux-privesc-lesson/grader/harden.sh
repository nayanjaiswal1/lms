cd /home/labuser/work/box || exit 1
m=$(stat -c %a opt/scripts/backup.sh) && [ $(( 0$m & 022 )) -eq 0 ] &&
! grep -q 'S3rv3r-R00m-42' home/dev/.bash_history && grep -q 'git pull' home/dev/.bash_history &&
! grep -q '/usr/bin/find' etc/sudoers.d/dev
