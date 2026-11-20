cd /home/labuser/work/day-63
ansible 'web:!web2' -i inventory.ini -m lineinfile -a "path=/home/labuser/work/day-63/out/{{ inventory_hostname }}.txt line=maintenance=on" >/dev/null 2>&1
