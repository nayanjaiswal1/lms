#!/bin/bash
cd /home/labuser/work/day-63 || exit 1
J=$(ansible-inventory -i inventory.ini --list 2>/dev/null) || exit 1
echo "$J" | jq -e '. as $r |
  (.web.hosts|sort)==["web1","web2"] and .db.hosts==["db1"] and (.app.children|sort)==["db","web"]
  and (["web1","web2","db1"] | all($r._meta.hostvars[.] | .ansible_connection=="local" and .env=="lab"))
  and (._meta.hostvars.web2.http_port|tostring)=="8081"
  and (._meta.hostvars.web1.http_port==null)' >/dev/null || exit 1
n=$(ansible -i inventory.ini all -m ping 2>/dev/null | grep -c '"ping": "pong"')
[ "$n" -eq 3 ]
