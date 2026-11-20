cd /home/labuser/work/day-08
curl -s -o body.txt -w '%{http_code}' "http://127.0.0.1:$(cat port)/status" > code.txt
sleep 0.5
