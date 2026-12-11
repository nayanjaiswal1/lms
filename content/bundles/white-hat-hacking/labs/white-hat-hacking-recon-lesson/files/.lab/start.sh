while [ ! -f /tmp/.target/services.py ]; do sleep 0.3; done
exec python3 /tmp/.target/services.py
