cd ~/work && p=$(curl -s http://127.0.0.1:8080/robots.txt | awk "/old/{print \$2}") && curl -s http://127.0.0.1:8080$p | grep -o "FLAG{[^}]*}" > answers/robots-flag.txt
