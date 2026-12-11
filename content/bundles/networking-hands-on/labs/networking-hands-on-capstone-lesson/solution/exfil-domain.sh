cd ~/work && tshark -r incident.pcap -Y dns -T fields -e dns.qry.name | grep -o '[^.]*\.[^.]*\.test$' | sort | uniq -c | sort -n | awk 'NR==1{print $2}' > answers/exfil-domain.txt
