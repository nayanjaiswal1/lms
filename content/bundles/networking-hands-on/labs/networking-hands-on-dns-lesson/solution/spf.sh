cd ~/work && dig +short @127.0.0.1 -p 5353 shopx.test TXT | grep -o 'include:[^ "]*' | cut -d: -f2 > answers/spf.txt
