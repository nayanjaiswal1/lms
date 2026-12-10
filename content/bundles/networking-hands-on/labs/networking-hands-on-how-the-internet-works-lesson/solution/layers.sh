cd ~/work && tshark -r capture.pcap -Y http.request -T fields -e frame.protocols > answers/layers.txt
