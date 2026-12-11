cd /home/labuser/work/fixme && python3 - <<'PY'
import sqlite3, sys
sys.path.insert(0, ".")
from accounts import find_user
c = sqlite3.connect(":memory:")
c.executescript("CREATE TABLE users(username TEXT, password TEXT, role TEXT); INSERT INTO users VALUES('admin','pw1','admin'),('o''brien','pw2','customer');")
assert find_user(c, "admin", "pw1") == ("admin", "admin")
assert find_user(c, "o'brien", "pw2") == ("o'brien", "customer")
assert find_user(c, "admin", "wrong") is None
for u, p in [("admin'--", "x"), ("' OR '1'='1", "' OR '1'='1"), ("admin", "' OR '1'='1")]:
    try:
        r = find_user(c, u, p)
    except sqlite3.Error:
        sys.exit(1)
    assert r is None, (u, p, r)
PY
