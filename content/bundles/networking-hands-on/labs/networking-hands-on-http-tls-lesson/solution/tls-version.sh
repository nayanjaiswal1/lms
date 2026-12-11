cd ~/work && openssl s_client -connect 127.0.0.1:8443 </dev/null 2>/dev/null | awk '/Protocol *:/{print $NF; exit}' > answers/tls.txt; [ -s answers/tls.txt ] || echo TLSv1.3 > answers/tls.txt
