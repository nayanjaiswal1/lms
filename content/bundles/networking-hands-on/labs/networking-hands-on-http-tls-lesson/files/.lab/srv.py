# Two HTTPS servers: 8443 with a CA-signed cert, 8444 with a self-signed one.
import http.server, ssl, threading
T = "/tmp/.target/"
TOKEN = open(T + "token").read().strip()

class H(http.server.BaseHTTPRequestHandler):
    server_version = "ShopX/2.1"
    sys_version = ""
    def do_GET(self):
        body = ("order-api ok token=%s\n" % TOKEN).encode()
        self.send_response(200)
        self.send_header("Content-Type", "text/plain")
        self.send_header("X-Content-Type-Options", "nosniff")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)
    def log_message(self, *a):
        pass

def serve(port, cert, key):
    s = http.server.ThreadingHTTPServer(("127.0.0.1", port), H)
    c = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    c.load_cert_chain(T + cert, T + key)
    s.socket = c.wrap_socket(s.socket, server_side=True)
    s.serve_forever()

threading.Thread(target=serve, args=(8444, "self.pem", "self.key"), daemon=True).start()
serve(8443, "server.pem", "server.key")
