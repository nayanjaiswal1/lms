while [ ! -f /tmp/.target/app.py ]; do sleep 0.3; done
exec python3 /tmp/.target/app.py
