cat > /home/labuser/work/day-09/ssh_config <<'C'
Host lab
    HostName 127.0.0.1
    Port 2222
    User labuser
    IdentityFile /home/labuser/work/day-09/id_lab
    IdentitiesOnly yes
    UserKnownHostsFile /home/labuser/work/day-09/known_hosts
    StrictHostKeyChecking accept-new
C
