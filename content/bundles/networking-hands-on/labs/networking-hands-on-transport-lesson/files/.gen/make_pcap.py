# Builds probe.pcap: SYN probes to three ports with open, closed and filtered answers.
import logging
logging.getLogger("scapy.runtime").setLevel(logging.ERROR)
from scapy.all import IP, TCP, UDP, DNS, DNSQR, wrpcap
C, S = "10.0.5.10", "10.0.5.80"
p = [
    IP(src=C, dst=S) / TCP(sport=40100, dport=80, flags="S", seq=100),
    IP(src=S, dst=C) / TCP(sport=80, dport=40100, flags="SA", seq=900, ack=101),
    IP(src=C, dst=S) / TCP(sport=40100, dport=80, flags="R", seq=101),
    IP(src=C, dst=S) / TCP(sport=40101, dport=23, flags="S", seq=200),
    IP(src=S, dst=C) / TCP(sport=23, dport=40101, flags="RA", seq=0, ack=201),
]
for _ in range(3):
    p.append(IP(src=C, dst=S) / TCP(sport=40102, dport=3306, flags="S", seq=300))
p.append(IP(src=C, dst="10.0.5.53") / UDP(sport=50000, dport=53) / DNS(rd=1, qd=DNSQR(qname="db.shopx.test")))
t = 1765000000
for i, x in enumerate(p):
    x.time = t + (i if i < 5 else 5 + 2 ** (i - 5))
wrpcap("probe.pcap", p)
