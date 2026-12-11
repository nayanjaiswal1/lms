cd ~/work && tshark -r lan.pcap -Y "arp.opcode==2 && arp.src.proto_ipv4==192.168.1.1" -T fields -e arp.src.hw_mac | sort | uniq -c | sort -rn | awk "NR==1{print \$2}" > answers/attacker-mac.txt
