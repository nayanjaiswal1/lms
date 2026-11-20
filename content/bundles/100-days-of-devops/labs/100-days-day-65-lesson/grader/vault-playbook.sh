#!/bin/bash
D=/home/labuser/work/day-65
cd "$D" || exit 1
[ "$(head -n1 secrets.yml)" = '$ANSIBLE_VAULT;1.1;AES256' ] || exit 1
grep -q 'no_log' secure.yml || exit 1
rm -f out/db.env
if ansible-playbook -i inventory.ini secure.yml >/dev/null 2>&1; then exit 1; fi
[ ! -e out/db.env ] || exit 1
pw=$(sed -n 's/^db_password: //p' .orig/secrets.yml)
ansible-playbook -i inventory.ini secure.yml --vault-password-file .vault_pass 2>&1 | grep -qF -- "$pw" && exit 1
[ "$(cat out/db.env 2>/dev/null)" = "DB_PASSWORD=$pw" ] || exit 1
[ "$(stat -c %a out/db.env)" = "600" ] || exit 1
c=$(ansible-playbook -i inventory.ini secure.yml --vault-password-file .vault_pass 2>&1 | sed -n 's/^app1 .*changed=\([0-9]*\) .*/\1/p')
[ "$c" = "0" ]
