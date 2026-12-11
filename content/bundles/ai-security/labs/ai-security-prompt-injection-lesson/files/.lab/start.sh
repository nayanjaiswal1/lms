while [ ! -f /tmp/.target/app.py ]; do sleep 0.3; done
cd /tmp/.target && exec python3 app.py
