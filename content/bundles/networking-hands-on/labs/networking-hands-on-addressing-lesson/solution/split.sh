cd ~/work && python3 -c "import ipaddress as i; [print(s) for s in i.ip_network('192.168.50.0/24').subnets(new_prefix=26)]" > answers/split.txt
