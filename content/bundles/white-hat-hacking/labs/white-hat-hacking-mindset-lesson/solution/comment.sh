cd ~/work && curl -s http://127.0.0.1:8080/ | grep -o "dev / [^ ]*" | cut -d" " -f3 > answers/staging-password.txt
