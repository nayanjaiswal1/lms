cd /home/labuser/work && mkdir -p answers /tmp/.target
[ -f .lab/dns.py ] && mv -f .lab/dns.py /tmp/.target/dns.py
for i in $(seq 40); do dig +short +time=1 +tries=1 @127.0.0.1 -p 5353 shopx.test A | grep -q 203.0.113.80 && exit 0; sleep 0.5; done
exit 1
