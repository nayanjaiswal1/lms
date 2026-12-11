cd ~/work && dig @127.0.0.1 -p 5353 shopx.test AXFR | awk '$4=="A" && $5 ~ /^10\./ {print $1}' | sed 's/\.$//' > answers/internal.txt
