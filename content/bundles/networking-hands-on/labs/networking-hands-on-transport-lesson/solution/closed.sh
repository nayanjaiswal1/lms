cd ~/work && tshark -r probe.pcap -Y "tcp.flags.reset==1 && ip.src==10.0.5.80" -T fields -e tcp.srcport > answers/closed.txt
