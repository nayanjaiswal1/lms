cd /home/labuser/work/day-03/sudoers.d
rm -f 90-deploy
echo '%deploy ALL=(root) NOPASSWD: /usr/bin/systemctl restart myapp' > 90-deploy
chmod 440 90-deploy