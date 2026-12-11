cd ~/work && dig +short @127.0.0.1 -p 5353 shopx.test MX | awk '{print $2}' | sed 's/\.$//' > answers/mx.txt
