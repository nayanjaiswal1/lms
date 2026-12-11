cd ~/work && tshark -r lan.pcap -Y 'vlan && ip.src==10.20.0.5' -T fields -e vlan.id > answers/payments-vlan.txt
