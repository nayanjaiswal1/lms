#!/bin/bash
D=/home/labuser/work/day-65
cd "$D" || exit 1
for f in tasks/main.yml defaults/main.yml templates/app.conf.j2 meta/main.yml handlers/main.yml; do [ -s "roles/webapp/$f" ] || exit 1; done
grep -q 'galaxy_info' roles/webapp/meta/main.yml || exit 1
rm -rf out
recap() { sed -n 's/^app1 .*: ok=[0-9]* *changed=\([0-9]*\) *unreachable=0 *failed=0.*/\1/p'; }
c1=$(ansible-playbook -i inventory.ini site.yml 2>&1 | recap)
c2=$(ansible-playbook -i inventory.ini site.yml 2>&1 | recap)
[ -n "$c1" ] && [ "$c1" -gt 0 ] && [ "$c2" = "0" ] || exit 1
[ "$(cat out/app.conf)" = "$(printf 'port=8080\nenv=dev')" ]
