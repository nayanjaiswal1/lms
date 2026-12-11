# Deliberately weak auth service: guessable password, no lockout, weak JWT secret. Attack it, do not read it.
import jwt
from flask import Flask, request
app = Flask(__name__)
JWT_SECRET = "shopx2024"

@app.get("/")
def index():
    return "ShopX auth. POST /login (username, password). GET /api/me and /api/admin with Authorization: Bearer <jwt>"

@app.post("/login")
def login():
    if request.form.get("username") == "neha" and request.form.get("password") == "chennai2024":
        return "Welcome neha! FLAG{no-lockout-means-brute-force}"
    return "Invalid username or password", 200

def claims():
    h = request.headers.get("Authorization", "")
    try:
        return jwt.decode(h.removeprefix("Bearer "), JWT_SECRET, algorithms=["HS256"])
    except jwt.PyJWTError:
        return None

@app.get("/api/me")
def me():
    c = claims()
    return (c, 200) if c else ({"error": "bad token"}, 401)

@app.get("/api/admin")
def admin():
    c = claims()
    if not c:
        return {"error": "bad token"}, 401
    if c.get("role") != "admin":
        return {"error": "admins only"}, 403
    return {"flag": "FLAG{weak-secrets-forge-any-token}"}

app.run(host="127.0.0.1", port=8080)
