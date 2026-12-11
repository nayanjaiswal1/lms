# Deliberately vulnerable shop: string-built SQL everywhere. Attack it, do not read it.
import sqlite3
from flask import Flask, request
app = Flask(__name__)
db = sqlite3.connect(":memory:", check_same_thread=False)
db.executescript("""
CREATE TABLE users (id INTEGER PRIMARY KEY, username TEXT, password TEXT, role TEXT, api_key TEXT);
INSERT INTO users VALUES (1,'admin','x9!Lq2#pZ','admin','sk_live_7f3a9c1e5b');
INSERT INTO users VALUES (2,'priya','chai4ever','customer','sk_live_0000000001');
CREATE TABLE products (id INTEGER PRIMARY KEY, name TEXT, price INTEGER);
INSERT INTO products VALUES (1,'Masala chai',40),(2,'Filter coffee',50),(3,'Samosa',20);
""")

@app.get("/")
def index():
    return '<form method=post action=/login>user <input name=username> pass <input name=password type=password><button>Login</button></form><a href="/search?q=chai">search</a>'

@app.post("/login")
def login():
    q = "SELECT username, role FROM users WHERE username = '%s' AND password = '%s'" % (
        request.form.get("username", ""), request.form.get("password", ""))
    try:
        row = db.execute(q).fetchone()
    except sqlite3.Error as e:
        return "SQL error: %s" % e, 500
    if not row:
        return "Invalid credentials", 401
    msg = "Welcome %s (%s)" % row
    if row[1] == "admin":
        msg += " FLAG{or-1-equals-1-still-works}"
    return msg

@app.get("/search")
def search():
    q = "SELECT name, price FROM products WHERE name LIKE '%%%s%%'" % request.args.get("q", "")
    try:
        rows = db.execute(q).fetchall()
    except sqlite3.Error as e:
        return "SQL error: %s" % e, 500
    return "<ul>" + "".join("<li>%s - Rs %s</li>" % r for r in rows) + "</ul>"

app.run(host="127.0.0.1", port=8080)
