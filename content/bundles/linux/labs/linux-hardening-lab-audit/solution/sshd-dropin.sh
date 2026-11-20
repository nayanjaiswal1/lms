mkdir -p /home/labuser/work/audit/sshd_config.d
printf 'PasswordAuthentication no\nPermitRootLogin no\nMaxAuthTries 3\n' > /home/labuser/work/audit/sshd_config.d/10-hardening.conf
