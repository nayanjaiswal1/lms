cd /home/labuser/work/day-63
O=/home/labuser/work/day-63/out
ansible db -i inventory.ini -m file -a "path=$O state=directory" >/dev/null 2>&1
ansible web -i inventory.ini -m copy -a "dest=$O/{{ inventory_hostname }}.txt content='{{ inventory_hostname }} serves {{ http_port | default(80) }}'" >/dev/null 2>&1
ansible db -i inventory.ini -m file -a "path=$O/db state=directory mode=0750" >/dev/null 2>&1
