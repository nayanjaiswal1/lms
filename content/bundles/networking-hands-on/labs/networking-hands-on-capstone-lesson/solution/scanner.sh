cd ~/work && tshark -r incident.pcap -Y 'tcp.flags==0x002' -T fields -e ip.src -e tcp.dstport | sort -u | cut -f1 | sort | uniq -c | sort -rn | awk 'NR==1{print $2}' > answers/scanner.txt
