# Deliberately vulnerable notes app: IDOR, stored XSS, no CSRF tokens. Attack it, do not read it.
from flask import Flask, request, session, jsonify, redirect
app = Flask(__name__)
app.secret_key = "lab-only-not-secret"
USERS = {"priya": {"id": 2, "password": "chai4ever", "email": "priya@shopx.test"},
         "admin": {"id": 1, "password": "N0t-Guessable-91!", "email": "admin@shopx.test"}}  # ggignore: fake lab credential, not a secret
NOTES = {1: {"owner": 1, "text": "Q3 vendor list. FLAG{ids-are-not-authorization}"},
         2: {"owner": 2, "text": "Buy more cardamom"}}
COMMENTS = ["<b>Ravi</b>: Love the chai!"]

def me():
    u = session.get("user")
    return (u, USERS[u]) if u in USERS else (None, None)

@app.get("/")
def index():
    return "ShopX notes. POST /login (username, password). GET /api/notes/&lt;id&gt;. GET/POST /guestbook. POST /account/email"

@app.post("/login")
def login():
    u, p = request.form.get("username"), request.form.get("password")
    if u in USERS and USERS[u]["password"] == p:
        session["user"] = u
        return "logged in as %s (id %d)\n" % (u, USERS[u]["id"])
    return "bad credentials\n", 401

@app.get("/api/notes/<int:nid>")
def note(nid):
    u, _ = me()
    if not u:
        return jsonify(error="login required"), 401
    n = NOTES.get(nid)  # BUG: never checks n["owner"]
    return (jsonify(id=nid, **n), 200) if n else (jsonify(error="not found"), 404)

@app.route("/guestbook", methods=["GET", "POST"])
def guestbook():
    if request.method == "POST":
        COMMENTS.append("<b>%s</b>: %s" % (request.form.get("name", "anon"), request.form.get("text", "")))
        return redirect("/guestbook")
    return "<html><body><h1>Guestbook</h1>" + "".join("<p>%s</p>" % c for c in COMMENTS) + "</body></html>"

@app.post("/account/email")
def change_email():
    u, user = me()
    if not u:
        return "login required\n", 401
    user["email"] = request.form.get("email", user["email"])
    return "email changed to %s\n" % user["email"]

app.run(host="127.0.0.1", port=8080)
