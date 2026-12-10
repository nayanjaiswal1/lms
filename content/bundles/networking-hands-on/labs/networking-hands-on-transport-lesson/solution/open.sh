cd ~/work && tshark -r probe.pcap -Y "tcp.flags.syn==1 && tcp.flags.ack==1" -T fields -e tcp.srcport > answers/open.txt
