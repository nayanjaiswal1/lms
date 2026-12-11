cd ~/work && python3 -c "import ipaddress as i; n=i.ip_network('10.20.37.128/26'); [print(h) for h in open('hosts.txt').read().split() if i.ip_address(h) in n]" > answers/members.txt
