for p in 8080 8081 9090; do timeout 2 bash -c "</dev/tcp/127.0.0.1/$p" 2>/dev/null && echo $p; done > /home/labuser/work/answers/open-ports.txt
true
