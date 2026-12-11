cd /home/labuser/work && mkdir -p answers /tmp/.target
[ -f .lab/services.py ] && mv -f .lab/services.py /tmp/.target/services.py
for i in $(seq 40); do curl -sf -o /dev/null --max-time 1 http://127.0.0.1:8080/ && exit 0; sleep 0.5; done
exit 1
