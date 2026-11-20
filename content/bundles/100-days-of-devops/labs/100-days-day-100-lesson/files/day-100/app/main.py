"""orders-svc: a tiny orders service. PORT sets the port, ERR_EVERY=N makes every Nth /orders request fail (for tests)."""
import http.server
import json
import os
import threading
import time
from urllib.parse import parse_qs, urlparse

HERE = os.path.dirname(os.path.abspath(__file__))
VERSION = open(os.path.join(HERE, "VERSION")).read().strip()
UNIT_PRICE = 5
lock = threading.Lock()
stats = {"requests": 0, "errors": 0, "orders": 0}


def parse_qty(query):
    """'qty=3' -> 3. Anything else raises ValueError."""
    values = parse_qs(query).get("qty")
    if not values or not values[0].isdigit():
        raise ValueError("qty must be a whole number")
    return int(values[0])


def price(qty):
    return qty * UNIT_PRICE


class Handler(http.server.BaseHTTPRequestHandler):
    def reply(self, code, body, ctype="text/plain"):
        data = body.encode()
        self.send_response(code)
        self.send_header("Content-Type", ctype)
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)
        if self.path.split("?")[0] != "/metrics":
            with lock:
                stats["requests"] += 1
                stats["errors"] += code >= 500
            line = "%s %s %s %d\n" % (time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), self.command, self.path, code)
            os.write(2, line.encode())

    def do_GET(self):
        url = urlparse(self.path)
        if url.path == "/healthz":
            return self.reply(200, "ok\n")
        if url.path == "/version":
            return self.reply(200, VERSION + "\n")
        if url.path == "/metrics":
            with lock:
                body = "app_requests_total %d\napp_errors_total %d\napp_info{version=\"%s\"} 1\n" % (stats["requests"], stats["errors"], VERSION)
            return self.reply(200, body)
        if url.path == "/orders":
            try:
                qty = parse_qty(url.query)
            except ValueError as exc:
                return self.reply(400, str(exc) + "\n")
            with lock:
                stats["orders"] += 1
                n = stats["orders"]
            every = int(os.environ.get("ERR_EVERY", "0"))
            if every and n % every == 0:
                return self.reply(500, "injected failure\n")
            try:
                return self.reply(200, json.dumps({"qty": qty, "total": price(qty)}) + "\n", "application/json")
            except Exception:
                return self.reply(500, "internal error\n")
        return self.reply(404, "not found\n")

    def log_message(self, *args):
        pass


if __name__ == "__main__":
    http.server.ThreadingHTTPServer(("127.0.0.1", int(os.environ.get("PORT", "8000"))), Handler).serve_forever()
