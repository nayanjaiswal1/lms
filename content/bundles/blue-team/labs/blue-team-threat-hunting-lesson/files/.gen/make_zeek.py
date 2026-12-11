# Builds zeek/conn.log and zeek/dns.log (Zeek TSV format) with a beacon, DNS tunnelling and a large upload.
import base64, os, random
r = random.Random(5)
os.makedirs("zeek", exist_ok=True)
T0 = 1764720000.0
conn, dns = [], []
def c(ts, src, dst, port, proto, service, dur, ob, rb):
    conn.append((ts, "C%08x" % r.getrandbits(32), src, r.randint(40000, 60000), dst, port, proto, service, "%.3f" % dur, ob, rb, "SF"))
def q(ts, src, name, qtype="A", ans="-"):
    dns.append((ts, "C%08x" % r.getrandbits(32), src, r.randint(40000, 60000), "10.0.0.2", 53, "udp", name, qtype, ans))
hosts = ["10.0.2.%d" % i for i in range(3, 40)]
sites = [("142.250.183.%d" % r.randint(1, 250), "www.google.com"), ("13.107.42.14", "outlook.office365.com"), ("104.18.32.7", "cdn.shopx.test"), ("140.82.112.3", "github.com")]
for i in range(1500):
    ts = T0 + r.uniform(0, 8 * 3600)
    ip, name = r.choice(sites)
    src = r.choice(hosts)
    q(ts - 0.05, src, name, "A", ip)
    c(ts, src, ip, 443, "tcp", "ssl", r.uniform(0.2, 90), r.randint(500, 40000), r.randint(2000, 900000))
ts = T0 + 600
while ts < T0 + 8 * 3600:  # beacon
    c(ts, "10.0.2.17", "45.77.10.9", 443, "tcp", "ssl", r.uniform(0.1, 0.4), r.randint(300, 340), r.randint(200, 260))
    ts += 60 + r.uniform(-2, 2)
data = base64.b32encode(b"x" * 900 + b"customers.csv chunk").decode().strip("=").lower()
for n in range(0, len(data), 30):  # dns tunnel
    q(T0 + 3 * 3600 + n, "10.0.2.17", "%s.%d.t.cdn-metrics.test" % (data[n:n + 30], n // 30), "TXT")
c(T0 + 5 * 3600, "10.0.3.50", "203.0.113.200", 443, "tcp", "ssl", 840.0, 2400000000, 41000)  # big upload
c(T0 + 2 * 3600, "10.0.3.50", "10.0.8.20", 873, "tcp", "-", 1200.0, 3800000000, 90000)  # internal backup (not exfil)
def write(path, path_name, fields, types, rows):
    with open(path, "w") as f:
        f.write("#separator \\x09\n#path\t%s\n#fields\t%s\n#types\t%s\n" % (path_name, "\t".join(fields), "\t".join(types)))
        for row in sorted(rows):
            f.write("\t".join("%.6f" % v if i == 0 else str(v) for i, v in enumerate(row)) + "\n")
write("zeek/conn.log", "conn", ["ts", "uid", "id.orig_h", "id.orig_p", "id.resp_h", "id.resp_p", "proto", "service", "duration", "orig_bytes", "resp_bytes", "conn_state"],
      ["time", "string", "addr", "port", "addr", "port", "enum", "string", "interval", "count", "count", "string"], conn)
write("zeek/dns.log", "dns", ["ts", "uid", "id.orig_h", "id.orig_p", "id.resp_h", "id.resp_p", "proto", "query", "qtype_name", "answers"],
      ["time", "string", "addr", "port", "addr", "port", "enum", "string", "string", "vector[string]"], dns)
