cd ~/work && tshark -r capture.pcap -Y dns.a -T fields -e dns.a > answers/server-ip.txt
