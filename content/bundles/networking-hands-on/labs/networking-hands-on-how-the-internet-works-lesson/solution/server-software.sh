cd ~/work && tshark -r capture.pcap -Y http.response -T fields -e http.server > answers/server.txt
