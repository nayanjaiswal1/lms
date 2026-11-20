cd /home/labuser/work/day-09
[ -s sshd.pid ] && kill -0 "$(cat sshd.pid)" 2>/dev/null || /usr/sbin/sshd -f /home/labuser/work/day-09/sshd_config >/dev/null 2>&1 </dev/null
sleep 1
ssh -i id_lab -p 2222 -o IdentitiesOnly=yes -o StrictHostKeyChecking=accept-new -o UserKnownHostsFile=/home/labuser/work/day-09/known_hosts 127.0.0.1 'id -un' >/dev/null
