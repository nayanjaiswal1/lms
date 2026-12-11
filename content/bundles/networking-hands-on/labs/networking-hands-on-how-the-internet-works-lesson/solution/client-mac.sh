cd ~/work && tshark -r capture.pcap -Y ip.src==192.168.1.23 -T fields -e eth.src | sort -u > answers/client-mac.txt
