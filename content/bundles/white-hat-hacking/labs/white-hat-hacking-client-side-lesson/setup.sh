cd /home/labuser/work && mkdir -p answers /tmp/.target
[ -f .lab/app.py ] && mv -f .lab/app.py /tmp/.target/app.py
for i in $(seq 40); do curl -sf -o /dev/null --max-time 1 http://127.0.0.1:8080/ && exit 0; sleep 0.5; done
exit 1
