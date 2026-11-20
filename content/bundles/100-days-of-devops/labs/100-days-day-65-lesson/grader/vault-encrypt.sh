#!/bin/bash
D=/home/labuser/work/day-65
cd "$D" || exit 1
[ -s .vault_pass ] || exit 1
m=$(stat -c %a .vault_pass); [ "$m" = "600" ] || [ "$m" = "400" ] || exit 1
[ "$(head -n1 secrets.yml)" = '$ANSIBLE_VAULT;1.1;AES256' ] || exit 1
pw=$(sed -n 's/^db_password: //p' .orig/secrets.yml)
[ -n "$pw" ] && ! grep -qF -- "$pw" secrets.yml || exit 1
ansible-vault view --vault-password-file .vault_pass secrets.yml 2>/dev/null > /tmp/day65-view.$$ || { rm -f /tmp/day65-view.$$; exit 1; }
cmp -s /tmp/day65-view.$$ .orig/secrets.yml; r=$?
rm -f /tmp/day65-view.$$
[ $r -eq 0 ]
