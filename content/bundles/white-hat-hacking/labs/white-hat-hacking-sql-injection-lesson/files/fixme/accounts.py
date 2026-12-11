import sqlite3


def find_user(conn: sqlite3.Connection, username: str, password: str):
    """Return (username, role) when the credentials match, else None."""
    query = f"SELECT username, role FROM users WHERE username = '{username}' AND password = '{password}'"
    return conn.execute(query).fetchone()
