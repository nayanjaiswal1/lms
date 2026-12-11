cd ~/work && tshark -r lan.pcap -Y "arp.opcode==2 && arp.src.proto_ipv4==192.168.1.1" -T fields -e arp.src.hw_mac | head -1 > answers/gateway-mac.txt
