cd ~/work && tshark -r probe.pcap -Y "tcp.flags.syn==1 && tcp.flags.ack==0 && tcp.dstport==3306" | wc -l > answers/syn-count.txt
