cd ~/work && grep -i sqlmap logs/access.log | awk '{print $1}' | sort -u > answers/sqlmap.txt
