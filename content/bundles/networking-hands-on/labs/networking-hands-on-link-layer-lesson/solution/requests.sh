cd ~/work && tshark -r lan.pcap -Y "arp.opcode == 1" | wc -l > answers/arp-requests.txt
