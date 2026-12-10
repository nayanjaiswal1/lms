while [ ! -f /tmp/.target/agent.py ]; do sleep 0.3; done
cd /tmp/.target && exec python3 agent.py
