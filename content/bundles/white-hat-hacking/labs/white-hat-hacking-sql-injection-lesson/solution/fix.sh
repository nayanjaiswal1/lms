cat > ~/work/fixme/accounts.py <<'PY'
import sqlite3


def find_user(conn: sqlite3.Connection, username: str, password: str):
    """Return (username, role) when the credentials match, else None."""
    return conn.execute(
        "SELECT username, role FROM users WHERE username = ? AND password = ?", (username, password)
    ).fetchone()
PY
