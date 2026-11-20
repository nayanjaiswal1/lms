cd /home/labuser/work/day-63
mkdir -p group_vars host_vars
echo 'service_port: 80' > group_vars/web.yml
echo 'service_port: 8082' > host_vars/web2.yml