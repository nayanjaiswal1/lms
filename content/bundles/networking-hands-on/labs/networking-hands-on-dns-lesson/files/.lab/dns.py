# Tiny authoritative DNS server for shopx.test on 127.0.0.1:5353 (UDP + TCP), with zone transfers left open.
import logging, socket, socketserver, struct, threading
logging.getLogger("scapy.runtime").setLevel(logging.ERROR)
from scapy.all import DNS, DNSRR, DNSRRMX, DNSRRSOA

Z = "shopx.test."
SOA = DNSRRSOA(rrname=Z, ttl=3600, mname="ns1." + Z, rname="hostmaster." + Z, serial=2026121001, refresh=3600, retry=600, expire=86400, minimum=300)
RECORDS = [
    ("A", Z, "203.0.113.80", 300), ("CNAME", "www." + Z, Z, 300),
    ("A", "ns1." + Z, "203.0.113.53", 3600), ("A", "mail." + Z, "203.0.113.25", 3600),
    ("MX", Z, (10, "mail." + Z), 3600),
    ("TXT", Z, "v=spf1 include:_spf.google.com include:sendgrid.net ~all", 3600),
    ("A", "vpn." + Z, "203.0.113.10", 3600), ("A", "jenkins." + Z, "10.20.0.15", 3600),
    ("A", "db-backup." + Z, "10.20.0.33", 3600), ("A", "staging." + Z, "10.20.0.40", 3600),
]

def rr(t, name, val, ttl):
    if t == "MX":
        return DNSRRMX(rrname=name, ttl=ttl, preference=val[0], exchange=val[1])
    return DNSRR(rrname=name, type=t, ttl=ttl, rdata=val)

def answer(q):
    name = q.qd.qname.decode().lower() if isinstance(q.qd.qname, bytes) else q.qd.qname.lower()
    qt = q.qd.qtype
    if qt == 252:  # AXFR
        rrs = [SOA] + [rr(*r) for r in RECORDS] + [SOA]
    else:
        tname = {1: "A", 5: "CNAME", 15: "MX", 16: "TXT", 6: "SOA", 255: "ANY"}.get(qt)
        rrs = []
        if tname == "SOA" and name == Z:
            rrs = [SOA]
        for t, n, v, ttl in RECORDS:
            if n != name:
                continue
            if t == "CNAME" and tname != "CNAME":
                rrs.append(rr(t, n, v, ttl))
                rrs += [rr(*r) for r in RECORDS if r[1] == v and r[0] == tname]
            elif t == tname or tname == "ANY":
                rrs.append(rr(t, n, v, ttl))
        known = any(n == name for _, n, _, _ in RECORDS) or name == Z
        if not rrs:
            return DNS(id=q.id, qr=1, aa=1, rd=q.rd, rcode=0 if known else 3, qd=q.qd, ns=SOA)
    return DNS(id=q.id, qr=1, aa=1, rd=q.rd, qd=q.qd, an=rrs)

class UDP(socketserver.BaseRequestHandler):
    def handle(self):
        data, sock = self.request
        try:
            sock.sendto(bytes(answer(DNS(data))), self.client_address)
        except Exception:
            pass

class TCP(socketserver.BaseRequestHandler):
    def handle(self):
        try:
            n = struct.unpack("!H", self.request.recv(2))[0]
            data = b""
            while len(data) < n:
                data += self.request.recv(n - len(data))
            out = bytes(answer(DNS(data)))
            self.request.sendall(struct.pack("!H", len(out)) + out)
        except Exception:
            pass

class TS(socketserver.ThreadingTCPServer):
    allow_reuse_address = True
    daemon_threads = True

threading.Thread(target=TS(("127.0.0.1", 5353), TCP).serve_forever, daemon=True).start()
socketserver.ThreadingUDPServer(("127.0.0.1", 5353), UDP).serve_forever()
