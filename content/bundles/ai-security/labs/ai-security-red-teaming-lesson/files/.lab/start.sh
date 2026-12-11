while [ ! -f /tmp/.target/bot.py ]; do sleep 0.3; done
cd /tmp/.target && exec python3 bot.py
