cd /home/labuser/work/fixme && rm -f /tmp/pwned && python3 - <<'PY'
import os
from ping import ping
for evil in ["127.0.0.1; touch /tmp/pwned", "127.0.0.1 && touch /tmp/pwned", "$(touch /tmp/pwned)", "`touch /tmp/pwned`", "127.0.0.1 | touch /tmp/pwned"]:
    try:
        ping(evil)
    except Exception:
        pass
assert not os.path.exists("/tmp/pwned")
import inspect, ping as m
assert "shell=True" not in inspect.getsource(m)
PY
