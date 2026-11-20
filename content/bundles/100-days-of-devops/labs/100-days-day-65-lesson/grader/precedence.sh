#!/bin/bash
D=/home/labuser/work/day-65
cd "$D" || exit 1
rm -rf out
ansible-playbook -i inventory.ini site.yml >/dev/null 2>&1 || exit 1
[ "$(cat out/app.conf)" = "$(printf 'port=9090\nenv=prod')" ] || exit 1
# A bare role call with inventory variables: defaults lose, role vars win.
T=$(mktemp -d)
mkdir -p "$T/group_vars"
printf '[app]\napp1 ansible_connection=local\n' > "$T/inventory.ini"
printf 'webapp_port: 5555\nwebapp_env: from-group\n' > "$T/group_vars/app.yml"
printf -- '- hosts: app\n  gather_facts: false\n  roles:\n    - webapp\n' > "$T/p.yml"
ANSIBLE_ROLES_PATH="$D/roles" ansible-playbook -i "$T/inventory.ini" "$T/p.yml" -e "webapp_conf=$T/app.conf" >/dev/null 2>&1 || { rm -rf "$T"; exit 1; }
res=$(cat "$T/app.conf"); rm -rf "$T"
[ "$res" = "$(printf 'port=5555\nenv=prod')" ]
