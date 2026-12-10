cd ~/work && grep 'cmd=' logs/access.log | awk '{print $7}' | cut -d? -f1 | sort -u > answers/webshell.txt
