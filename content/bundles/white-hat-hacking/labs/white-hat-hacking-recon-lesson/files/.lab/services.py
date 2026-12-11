# Fake network services for the recon lab: banners only, nothing real behind them.
import socketserver, threading
from http.server import BaseHTTPRequestHandler

class TS(socketserver.ThreadingTCPServer):
    allow_reuse_address = True
    daemon_threads = True

def banner(text):
    class H(socketserver.BaseRequestHandler):
        def handle(self):
            try:
                self.request.sendall(text.encode())
                self.request.settimeout(5)
                self.request.recv(1024)
            except OSError:
                pass
    return H

class Redis(socketserver.StreamRequestHandler):
    DATA = {b"flag": b"FLAG{unauthenticated-redis-is-a-gift}", b"session:42": b"admin"}
    def handle(self):
        self.request.settimeout(10)
        try:
            while True:
                line = self.rfile.readline()
                if not line:
                    return
                line = line.strip()
                if line.startswith(b"*"):  # RESP array: read bulk strings
                    args = []
                    for _ in range(int(line[1:] or 0)):
                        self.rfile.readline()
                        args.append(self.rfile.readline().strip())
                else:
                    args = line.split()
                if not args:
                    continue
                cmd = args[0].upper()
                if cmd == b"PING":
                    self.wfile.write(b"+PONG\r\n")
                elif cmd == b"INFO":
                    body = b"# Server\r\nredis_version:4.0.9\r\nredis_mode:standalone\r\nos:Linux 4.15.0 x86_64\r\n"
                    self.wfile.write(b"$%d\r\n%s\r\n" % (len(body), body))
                elif cmd == b"KEYS":
                    keys = list(self.DATA)
                    self.wfile.write(b"*%d\r\n" % len(keys) + b"".join(b"$%d\r\n%s\r\n" % (len(k), k) for k in keys))
                elif cmd == b"GET" and len(args) > 1:
                    v = self.DATA.get(args[1])
                    self.wfile.write(b"$-1\r\n" if v is None else b"$%d\r\n%s\r\n" % (len(v), v))
                elif cmd == b"QUIT":
                    self.wfile.write(b"+OK\r\n"); return
                else:
                    self.wfile.write(b"-ERR unknown command\r\n")
        except (OSError, ValueError):
            pass

class Web(BaseHTTPRequestHandler):
    server_version = "nginx/1.14.0"
    sys_version = ""
    PAGES = {"/": "<h1>ShopX internal</h1>", "/backup-2023/": "Index of /backup-2023/ - db.sql.gz FLAG{wordlists-find-forgotten-folders}"}
    def do_GET(self):
        body = self.PAGES.get(self.path)
        self.send_response(200 if body else 404)
        self.send_header("Content-Type", "text/html")
        self.end_headers()
        self.wfile.write((body or "Not Found").encode())
    def log_message(self, *a):
        pass

servers = [
    TS(("127.0.0.1", 2121), banner("220 (vsFTPd 2.3.4)\r\n")),
    TS(("127.0.0.1", 2222), banner("SSH-2.0-OpenSSH_7.2p2 Ubuntu-4ubuntu2.10\r\n")),
    TS(("127.0.0.1", 6379), Redis),
    TS(("127.0.0.1", 8080), Web),
]
for s in servers[1:]:
    threading.Thread(target=s.serve_forever, daemon=True).start()
servers[0].serve_forever()
