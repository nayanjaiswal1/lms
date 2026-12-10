cd ~/work && nmap -sT -p 1-10000 -oG - 127.0.0.1 | grep -o "[0-9]*/open" | cut -d/ -f1 | grep -vx 7681 > answers/open-ports.txt
