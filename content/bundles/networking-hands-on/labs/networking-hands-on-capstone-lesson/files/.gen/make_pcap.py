# Builds incident.pcap: background traffic, a port scan, cleartext FTP and DNS exfiltration.
import base64, logging, random
logging.getLogger("scapy.runtime").setLevel(logging.ERROR)
from scapy.all import IP, TCP, UDP, DNS, DNSQR, Raw, wrpcap
r = random.Random(7)
p = []
WEB, DB, SCAN, WS, FTP, RES = "10.0.0.10", "10.0.0.20", "10.0.0.99", "10.0.0.31", "10.0.0.40", "10.0.0.2"
for i in range(30):
    p.append(IP(src=WS, dst=WEB) / TCP(sport=50000 + i, dport=443, flags="S"))
    p.append(IP(src=WEB, dst=WS) / TCP(sport=443, dport=50000 + i, flags="SA"))
    p.append(IP(src=WS, dst=RES) / UDP(sport=53000 + i, dport=53) / DNS(rd=1, qd=DNSQR(qname=r.choice(["shopx.test", "cdn.shopx.test", "mail.shopx.test"]))))
ports = [21, 22, 23, 25, 53, 80, 110, 135, 139, 143, 443, 445, 993, 1433, 3306, 3389, 5432, 5900, 6379, 8080, 8443, 9200]
for prt in ports:
    p.append(IP(src=SCAN, dst=DB) / TCP(sport=61000, dport=prt, flags="S"))
    if prt in (22, 5432):
        p.append(IP(src=DB, dst=SCAN) / TCP(sport=prt, dport=61000, flags="SA"))
    else:
        p.append(IP(src=DB, dst=SCAN) / TCP(sport=prt, dport=61000, flags="RA"))
ftp, seq = [], {FTP: 1000, WS: 5000}
for line in [b"220 ShopX FTP ready\r\n", b"USER backup\r\n", b"331 Please specify the pass.\r\n", b"PASS lab-ftp-word\r\n", b"230 Login successful.\r\n", b"RETR customers.csv\r\n"]:
    src, dst = (FTP, WS) if line[:1].isdigit() else (WS, FTP)
    ftp.append(IP(src=src, dst=dst) / TCP(sport=21 if src == FTP else 51111, dport=51111 if src == FTP else 21, flags="PA", seq=seq[src], ack=seq[dst]) / Raw(line))
    seq[src] += len(line)
data = b"card-db-dump part 1 of 1"
enc = base64.b32encode(data).decode().rstrip("=").lower()
chunks = [enc[i:i + 20] for i in range(0, len(enc), 20)]
for n, c in enumerate(chunks):
    p.append(IP(src=DB, dst=RES) / UDP(sport=40000 + n, dport=53) / DNS(rd=1, qd=DNSQR(qname="%d.%s.x7.datasync-cdn.test" % (n, c), qtype="TXT")))
r.shuffle(p)
p[40:40] = ftp
for i, x in enumerate(p):
    x.time = 1765000000 + i * 0.05
wrpcap("incident.pcap", p)
