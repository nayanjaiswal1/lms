cd ~/work && python3 -c "import ipaddress as i; print(i.ip_network('10.20.37.130/26', strict=False).broadcast_address)" > answers/broadcast.txt
