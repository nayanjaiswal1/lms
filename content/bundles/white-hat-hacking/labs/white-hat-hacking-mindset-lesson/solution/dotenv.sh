cd ~/work && curl -s http://127.0.0.1:8080/.env | sed -n "s/^DB_PASSWORD=//p" > answers/db-password.txt
