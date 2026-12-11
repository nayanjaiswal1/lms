# Deliberately vulnerable tools app: path traversal, command injection, SSRF. Attack it, do not read it.
import os, secrets, subprocess, threading, urllib.request
from flask import Flask, request, abort
BASE = "/tmp/.target"
os.chdir(BASE)
SECRET = secrets.token_hex(16)  # only the app knows it: stands in for "reachable only from the server's network"

meta = Flask("metadata")
@meta.get("/latest/meta-data/iam/security-credentials/shopx-role")
def creds():
    if request.headers.get("X-Net") != SECRET:
        abort(403)
    return '{"AccessKeyId":"AKIALAB000000000SSRF","SecretAccessKey":"FLAG{ssrf-reaches-the-metadata-service}"}'
@meta.get("/")
def meta_root():
    if request.headers.get("X-Net") != SECRET:
        abort(403)
    return "latest/\n"
threading.Thread(target=lambda: meta.run(host="127.0.0.1", port=9001), daemon=True).start()

app = Flask(__name__)
@app.get("/")
def index():
    return "ShopX tools: /download?file=menu.txt  /ping?host=127.0.0.1  /fetch?url=http://example.com (internal metadata service at 127.0.0.1:9001)"

@app.get("/download")
def download():
    path = os.path.join(BASE, "public", request.args.get("file", ""))
    try:
        with open(path) as f:
            return f.read(), 200, {"Content-Type": "text/plain"}
    except OSError:
        return "not found", 404

@app.get("/ping")
def ping():
    host = request.args.get("host", "")
    out = subprocess.run("ping -c 1 -W 1 %s" % host, shell=True, capture_output=True, text=True, timeout=10)
    return "<pre>%s%s</pre>" % (out.stdout, out.stderr)

@app.get("/fetch")
def fetch():
    url = request.args.get("url", "")
    try:
        req = urllib.request.Request(url, headers={"X-Net": SECRET})
        return urllib.request.urlopen(req, timeout=3).read()
    except Exception as e:
        return "fetch failed: %s" % e, 502

app.run(host="127.0.0.1", port=8080)
