#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-92
mkdir -p "$D/.orig"
if [ ! -e "$D/.seeded" ]; then
  mkdir -p "$D/srv/app/conf" "$D/srv/app/bin" "$D/srv/tmp-share" "$D/srv/data/uploads" "$D/host/web01"
  echo "db_password=changeme" > "$D/srv/app/conf/db.ini";            chmod 666 "$D/srv/app/conf/db.ini"
  printf '#!/bin/sh\necho backup\n' > "$D/srv/app/bin/backup.sh";     chmod 4755 "$D/srv/app/bin/backup.sh"
  printf '#!/bin/sh\necho run\n' > "$D/srv/app/bin/run.sh";           chmod 755 "$D/srv/app/bin/run.sh"
  printf 'notes\n' > "$D/srv/data/report final.txt";                  chmod 646 "$D/srv/data/report final.txt"
  printf 'x\n' > "$D/srv/data/readme.txt";                            chmod 644 "$D/srv/data/readme.txt"
  chmod 777 "$D/srv/tmp-share"; chmod 1777 "$D/srv/data/uploads"
  ln -s ../conf/db.ini "$D/srv/app/bin/db-link"
  ssh-keygen -q -t ed25519 -N '' -f "$D/ssh_host_ed25519_key"
  cat > "$D/sshd_config" <<EOT
Port 22
HostKey $D/ssh_host_ed25519_key
UsePAM no
PermitRootLogin yes
PasswordAuthentication yes
PermitEmptyPasswords yes
PubkeyAuthentication yes
X11Forwarding yes
MaxAuthTries 10
LoginGraceTime 2m
AllowAgentForwarding yes
AllowTcpForwarding yes
ClientAliveInterval 0
Ciphers aes128-cbc,3des-cbc,aes256-ctr
MACs hmac-md5,hmac-sha2-256
Subsystem sftp /usr/lib/openssh/sftp-server

Match User deploy
    PasswordAuthentication yes
    PermitRootLogin yes
EOT
  cat > "$D/host/web01/sysctl.conf" <<'EOT'
# kernel settings for web01
kernel.randomize_va_space = 0
net.ipv4.ip_forward = 1
net.ipv4.conf.all.rp_filter = 0
#net.ipv4.tcp_syncookies = 1
net.ipv4.conf.all.accept_redirects=1
EOT
  cat > "$D/host/web01/login.defs" <<'EOT'
# password aging
PASS_MAX_DAYS   99999
PASS_MIN_DAYS   0
PASS_WARN_AGE   7
UMASK           022
ENCRYPT_METHOD  MD5
EOT
  cp -a "$D/sshd_config" "$D/.orig/sshd_config"
  cat > "$D/README.txt" <<'EOT'
Day 92: Linux hardening without root.
  srv/            a tree to audit for risky permissions
  sshd_config     a weak SSH daemon configuration (test: sshd -T -f sshd_config)
  host/web01/     sample sysctl.conf and login.defs to check
EOT
  touch "$D/.seeded"
fi
