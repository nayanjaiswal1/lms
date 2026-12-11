while [ ! -f /tmp/.target/ready ]; do sleep 0.3; done
exec python3 /tmp/.target/srv.py
