# Builds nat.pcap: the same flow captured inside (LAN) and outside (WAN) a NAT router.
import logging
logging.getLogger("scapy.runtime").setLevel(logging.ERROR)
from scapy.all import IP, TCP, wrpcap
IN, PUB, SRV = "192.168.1.23", "198.51.100.7", "203.0.113.80"
p = [
    IP(src=IN, dst=SRV, ttl=64) / TCP(sport=51515, dport=443, flags="S", seq=1),
    IP(src=PUB, dst=SRV, ttl=63) / TCP(sport=40001, dport=443, flags="S", seq=1),
    IP(src=SRV, dst=PUB, ttl=52) / TCP(sport=443, dport=40001, flags="SA", seq=9, ack=2),
    IP(src=SRV, dst=IN, ttl=51) / TCP(sport=443, dport=51515, flags="SA", seq=9, ack=2),
]
for i, x in enumerate(p):
    x.time = 1765000000 + i * 0.001
wrpcap("nat.pcap", p)
