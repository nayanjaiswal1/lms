cd ~/work && tshark -r incident.pcap -Y 'tcp.flags==0x012 && ip.dst==10.0.0.99' -T fields -e tcp.srcport | sort -n > answers/open-ports.txt
