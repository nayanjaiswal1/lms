cd ~/work/box && chmod 755 opt/scripts/backup.sh && sed -i '/mysql/d' home/dev/.bash_history && echo 'dev ALL=(root) NOPASSWD: /opt/scripts/rotate.sh' > etc/sudoers.d/dev
