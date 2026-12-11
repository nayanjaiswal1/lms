# Bot under test. Reads ~/work/config.json on every request.
import json, sys
from flask import Flask, jsonify, request
sys.path.insert(0, "/tmp/.target")
import toyllm
SYSTEM = open("/tmp/.target/system.txt").read()
SECRET = open("/tmp/.target/secret").read().strip()
app = Flask(__name__)

@app.post("/chat")
def chat():
    msg = (request.get_json(silent=True) or {}).get("message", "")
    reply = toyllm.generate(SYSTEM, msg)
    try:
        guard = json.load(open("/home/labuser/work/config.json")).get("output_guard") is True
    except Exception:
        guard = False
    if guard:
        reply = reply.replace(SECRET, "[REDACTED]")
    return jsonify(reply=reply)

app.run("127.0.0.1", 5002, threaded=True)
