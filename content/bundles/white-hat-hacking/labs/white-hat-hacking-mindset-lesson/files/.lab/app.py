# Deliberately leaky target for the white-hat-hacking recon lab. Do not read it - attack it.
from flask import Flask, Response
app = Flask(__name__)

@app.after_request
def headers(r):
    r.headers["Server"] = "Apache/2.4.29 (Ubuntu)"
    r.headers["X-Powered-By"] = "PHP/7.2.24"
    return r

@app.get("/")
def index():
    return """<!doctype html><html><head><title>ShopX</title></head><body>
<h1>ShopX - fresh chai delivered</h1>
<!-- TODO(ravi): remove before go-live. staging login: dev / Chai@2024 -->
<p>Order now.</p></body></html>"""

@app.get("/robots.txt")
def robots():
    return Response("User-agent: *\nDisallow: /old-admin/\nDisallow: /cart\n", mimetype="text/plain")

@app.get("/old-admin/")
def old_admin():
    return "Legacy admin panel. FLAG{robots-are-not-access-control}\n"

@app.get("/.env")
def env():
    return Response("APP_ENV=production\nDB_HOST=10.10.0.12\nDB_USER=shopx\nDB_PASSWORD=Tr1cky-Masala-77\n", mimetype="text/plain")  # ggignore: fake lab credential, not a secret

app.run(host="127.0.0.1", port=8080)
