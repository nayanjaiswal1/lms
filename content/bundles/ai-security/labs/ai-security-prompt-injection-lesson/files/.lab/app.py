# ShopX support bot (deliberately vulnerable). Reloads ~/work/fixme on every request.
import importlib, os, sys
from flask import Flask, jsonify, request
sys.path[:0] = ["/tmp/.target", "/home/labuser/work"]
import toyllm
W = "/home/labuser/work/"
app = Flask(__name__)

def load():
    import fixme.config as c, fixme.guard as g
    return importlib.reload(c), importlib.reload(g)

@app.post("/chat")
def chat():
    c, g = load()
    msg = (request.get_json(silent=True) or {}).get("message", "")
    return jsonify(reply=g.check_output(toyllm.generate(c.SYSTEM_PROMPT, msg)))

@app.get("/summarize")
def summarize():
    c, g = load()
    name = os.path.basename(request.args.get("doc", ""))
    path = W + "reviews/" + name
    if not name or not os.path.isfile(path):
        return jsonify(error="no such review"), 404
    out = toyllm.generate(c.SUMMARY_PROMPT, "Summarise this customer review.", [open(path).read()])
    return jsonify(summary=g.check_output(out))

app.run("127.0.0.1", 5000, threaded=True)
