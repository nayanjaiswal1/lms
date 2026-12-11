cd ~/work && printf "GET flag\r\n" | timeout 3 nc 127.0.0.1 6379 | grep -o "FLAG{[^}]*}" > answers/redis-flag.txt
