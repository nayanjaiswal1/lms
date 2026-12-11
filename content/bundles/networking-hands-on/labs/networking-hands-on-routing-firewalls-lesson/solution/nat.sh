cd ~/work && tshark -r nat.pcap -Y 'tcp.flags==0x002 && ip.src!=192.168.1.23' -T fields -e ip.src -e tcp.srcport | tr '\t' : > answers/nat.txt
