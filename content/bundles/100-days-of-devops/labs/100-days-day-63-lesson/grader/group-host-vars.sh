#!/bin/bash
cd /home/labuser/work/day-63 || exit 1
ansible-inventory -i inventory.ini --list 2>/dev/null | jq -e '
  (._meta.hostvars.web1.service_port|tostring)=="80"
  and (._meta.hostvars.web2.service_port|tostring)=="8082"
  and (._meta.hostvars.db1.service_port==null)
  and (._meta.hostvars.web2.http_port|tostring)=="8081"' >/dev/null
