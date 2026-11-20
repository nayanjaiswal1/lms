cd /home/labuser/work/day-65
cp .orig/secrets.yml secrets.yml
( umask 077; echo 'correct-horse-battery-staple' > .vault_pass )
chmod 600 .vault_pass
ansible-vault encrypt --vault-password-file .vault_pass secrets.yml >/dev/null 2>&1
