D=/home/labuser/work/day-92
cat > "$D/sshd_config" <<EOT
Port 22
HostKey $D/ssh_host_ed25519_key
UsePAM no
PermitRootLogin no
PasswordAuthentication no
PermitEmptyPasswords no
PubkeyAuthentication yes
X11Forwarding no
MaxAuthTries 3
LoginGraceTime 30
AllowAgentForwarding no
AllowTcpForwarding no
ClientAliveInterval 300
ClientAliveCountMax 2
AllowGroups ssh-users
Ciphers aes256-ctr,chacha20-poly1305@openssh.com
MACs hmac-sha2-256,hmac-sha2-512
Subsystem sftp /usr/lib/openssh/sftp-server

Match User deploy
    AllowTcpForwarding no
EOT
