while [ ! -f /tmp/.target/dns.py ]; do sleep 0.3; done
exec python3 /tmp/.target/dns.py
