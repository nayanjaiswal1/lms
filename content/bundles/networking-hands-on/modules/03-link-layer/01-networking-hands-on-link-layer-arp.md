---
kind: lesson
stable_key: networking-hands-on/link-layer/arp
course: networking-hands-on
section: link-layer
section_title: 'Chapter 3: Ethernet, ARP and VLANs'
section_position: 3
title: ARP and ARP Spoofing
position: 1
estimated_minutes: 20
source:
  - RFC 826 An Ethernet Address Resolution Protocol
  - MITRE ATT&CK T1557.002 ARP Cache Poisoning
  - Cisco Dynamic ARP Inspection documentation
---

## ARP: from IP to MAC

To send an IP packet on Ethernet you need the next hop's MAC. **ARP** asks:

```
Who has 192.168.1.1? Tell 192.168.1.23        (broadcast request)
192.168.1.1 is at 00:1a:2b:3c:4d:5e           (unicast reply)
```

Hosts cache answers (`ip neigh` on Linux, `arp -a` on Windows).

ARP has **no authentication**. Any host can send a reply, even one nobody
asked for (a *gratuitous ARP*), and most systems update their cache.

```knowledge-check
{
 "questions": [
  {
   "id": "nho-arp-basic-q1",
   "type": "mcq",
   "prompt": "Which command shows the ARP (neighbour) cache on Linux?",
   "options": [
    {
     "id": "a",
     "text": "ss -tln"
    },
    {
     "id": "b",
     "text": "arp-scan --spoof"
    },
    {
     "id": "c",
     "text": "ip neigh"
    },
    {
     "id": "d",
     "text": "ip route"
    }
   ],
   "correct": "c",
   "explanation": "ip neigh lists IP-to-MAC mappings the kernel has learned."
  }
 ]
}
```

## ARP spoofing (man in the middle)

An attacker on the same LAN repeatedly tells the victim "the gateway
192.168.1.1 is at *my* MAC" and tells the gateway "the victim is at *my*
MAC". Both send their traffic through the attacker, who forwards it on, and
can read anything unencrypted or tamper with it.

What it looks like in a capture:

- **one IP, two MACs**: replies for 192.168.1.1 from the real router's MAC
  and from another MAC;
- a flood of unsolicited ARP replies from one MAC.

Wireshark flags it as "duplicate use of IP address detected".

Defences:

- **Dynamic ARP Inspection** on managed switches (checks ARP against DHCP
  snooping bindings).
- Static ARP entries for critical gateways (doesn't scale).
- **Encryption** everywhere (TLS, SSH, VPN), so a man in the middle sees
  only ciphertext. This is the defence that always works.
- IDS alerts (arpwatch, Zeek) for MAC changes of the gateway.

```knowledge-check
{
 "questions": [
  {
   "id": "nho-arp-spoof-q1",
   "type": "mcq",
   "prompt": "In a capture, 192.168.1.1 is claimed by 00:1a:2b:3c:4d:5e and by 08:00:27:66:66:66, which sends a reply every second. What is most likely happening?",
   "options": [
    {
     "id": "a",
     "text": "08:00:27:66:66:66 is ARP-spoofing the gateway"
    },
    {
     "id": "b",
     "text": "The router has two network cards"
    },
    {
     "id": "c",
     "text": "DHCP is broken"
    },
    {
     "id": "d",
     "text": "Normal ARP caching"
    }
   ],
   "correct": "a",
   "explanation": "Repeated unsolicited replies from a second MAC for the gateway IP is the classic spoofing signature."
  }
 ]
}
```
