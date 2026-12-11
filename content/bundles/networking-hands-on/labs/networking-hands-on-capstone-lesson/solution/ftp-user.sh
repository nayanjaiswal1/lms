cd ~/work && tshark -r incident.pcap -Y 'ftp.request.command=="USER"' -T fields -e ftp.request.arg > answers/ftp-user.txt
