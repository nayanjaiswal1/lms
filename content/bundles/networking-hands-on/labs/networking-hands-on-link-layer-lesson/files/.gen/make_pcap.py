# Builds lan.pcap: normal ARP, an ARP-spoofing attacker, and 802.1Q-tagged frames.
import logging
logging.getLogger("scapy.runtime").setLevel(logging.ERROR)
from scapy.all import Ether, ARP, Dot1Q, IP, UDP, Raw, wrpcap
GW, GW_MAC = "192.168.1.1", "00:1a:2b:3c:4d:5e"
V, V_MAC = "192.168.1.23", "3c:22:fb:10:20:30"
ATT_MAC = "08:00:27:66:66:66"
BC = "ff:ff:ff:ff:ff:ff"
p = []
p.append(Ether(src=V_MAC, dst=BC) / ARP(op=1, hwsrc=V_MAC, psrc=V, pdst=GW))
p.append(Ether(src=GW_MAC, dst=V_MAC) / ARP(op=2, hwsrc=GW_MAC, psrc=GW, hwdst=V_MAC, pdst=V))
for h in (40, 41, 42):
    p.append(Ether(src=V_MAC, dst=BC) / ARP(op=1, hwsrc=V_MAC, psrc=V, pdst="192.168.1.%d" % h))
for _ in range(6):
    p.append(Ether(src=ATT_MAC, dst=V_MAC) / ARP(op=2, hwsrc=ATT_MAC, psrc=GW, hwdst=V_MAC, pdst=V))
    p.append(Ether(src=ATT_MAC, dst=GW_MAC) / ARP(op=2, hwsrc=ATT_MAC, psrc=V, hwdst=GW_MAC, pdst=GW))
p.append(Ether(src="aa:bb:cc:00:00:01", dst="aa:bb:cc:00:00:02") / Dot1Q(vlan=20) / IP(src="10.20.0.5", dst="10.20.0.9") / UDP(sport=5000, dport=514) / Raw(b"<13>payments-db: backup ok"))
p.append(Ether(src="aa:bb:cc:00:00:03", dst="aa:bb:cc:00:00:04") / Dot1Q(vlan=30) / IP(src="10.30.0.7", dst="10.30.0.1") / UDP(sport=5001, dport=53) / Raw(b"guest"))
for i, x in enumerate(p):
    x.time = 1765000000 + i * 0.5
wrpcap("lan.pcap", p)
