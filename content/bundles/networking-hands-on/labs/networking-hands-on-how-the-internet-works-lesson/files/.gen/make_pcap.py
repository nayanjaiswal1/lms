# Builds capture.pcap: a laptop looks up shop.example, opens TCP to it, fetches /menu over HTTP, closes.
import logging
logging.getLogger("scapy.runtime").setLevel(logging.ERROR)
from scapy.all import Ether, IP, UDP, TCP, DNS, DNSQR, DNSRR, Raw, wrpcap

C_MAC, R_MAC = "3c:22:fb:10:20:30", "00:1a:2b:3c:4d:5e"
C, DNS_SRV, WEB = "192.168.1.23", "192.168.1.1", "203.0.113.80"
CP = 51544
def l2(src_mac, dst_mac): return Ether(src=src_mac, dst=dst_mac)
up, down = l2(C_MAC, R_MAC), l2(R_MAC, C_MAC)
req = b"GET /menu HTTP/1.1\r\nHost: shop.example\r\nUser-Agent: curl/8.5.0\r\nAccept: */*\r\n\r\n"
body = b'{"items":["masala chai","filter coffee"]}'
resp = b"HTTP/1.1 200 OK\r\nServer: nginx/1.27.0\r\nContent-Type: application/json\r\nContent-Length: %d\r\n\r\n" % len(body) + body
pkts = [
    up / IP(src=C, dst=DNS_SRV) / UDP(sport=40001, dport=53) / DNS(id=0x1a2b, rd=1, qd=DNSQR(qname="shop.example")),
    down / IP(src=DNS_SRV, dst=C) / UDP(sport=53, dport=40001) / DNS(id=0x1a2b, qr=1, ra=1, qd=DNSQR(qname="shop.example"),
        an=DNSRR(rrname="shop.example", ttl=300, rdata=WEB)),
    up / IP(src=C, dst=WEB, ttl=64) / TCP(sport=CP, dport=80, flags="S", seq=1000),
    down / IP(src=WEB, dst=C, ttl=52) / TCP(sport=80, dport=CP, flags="SA", seq=5000, ack=1001),
    up / IP(src=C, dst=WEB) / TCP(sport=CP, dport=80, flags="A", seq=1001, ack=5001),
    up / IP(src=C, dst=WEB) / TCP(sport=CP, dport=80, flags="PA", seq=1001, ack=5001) / Raw(req),
    down / IP(src=WEB, dst=C, ttl=52) / TCP(sport=80, dport=CP, flags="A", seq=5001, ack=1001 + len(req)),
    down / IP(src=WEB, dst=C, ttl=52) / TCP(sport=80, dport=CP, flags="PA", seq=5001, ack=1001 + len(req)) / Raw(resp),
    up / IP(src=C, dst=WEB) / TCP(sport=CP, dport=80, flags="A", seq=1001 + len(req), ack=5001 + len(resp)),
    up / IP(src=C, dst=WEB) / TCP(sport=CP, dport=80, flags="FA", seq=1001 + len(req), ack=5001 + len(resp)),
    down / IP(src=WEB, dst=C, ttl=52) / TCP(sport=80, dport=CP, flags="FA", seq=5001 + len(resp), ack=1002 + len(req)),
    up / IP(src=C, dst=WEB) / TCP(sport=CP, dport=80, flags="A", seq=1002 + len(req), ack=5002 + len(resp)),
]
for i, p in enumerate(pkts):
    p.time = 1765000000 + i * 0.012
wrpcap("capture.pcap", pkts)
