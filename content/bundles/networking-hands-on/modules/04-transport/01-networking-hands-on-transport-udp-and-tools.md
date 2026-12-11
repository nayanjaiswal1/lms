---
kind: lesson
stable_key: networking-hands-on/transport/udp-and-tools
course: networking-hands-on
section: transport
section_title: 'Chapter 4: TCP, UDP and Ports'
section_position: 4
title: UDP, Amplification and Socket Tools
position: 1
estimated_minutes: 20
source:
  - RFC 768 User Datagram Protocol
  - CISA Alert TA14-017A UDP-Based Amplification Attacks
  - ss(8), nc(1) manual pages
---

## UDP: fire and forget

UDP has no handshake, no ordering, no retransmission: just ports and a
checksum. Used where speed beats reliability or the app handles it itself:
DNS, DHCP, NTP, SNMP, syslog, VoIP, games, and QUIC (HTTP/3).

Security consequences:

- **Source IP spoofing is easy**: without a handshake nothing proves the
  sender is real.
- **Amplification DDoS:** attacker sends small requests with the victim's
  IP as source to open UDP services that reply with much bigger answers
  (DNS ~50x, NTP monlist ~500x, memcached up to 50,000x). The victim drowns.
  Defence: don't run open resolvers/reflectors; ISPs apply ingress filtering
  (BCP 38).
- Scanning UDP is slow and ambiguous (open|filtered).

```knowledge-check
{
 "questions": [
  {
   "id": "nho-udp-amp-q1",
   "type": "mcq",
   "prompt": "Why are UDP services used for DDoS amplification and TCP services almost never?",
   "options": [
    {
     "id": "a",
     "text": "TCP has no ports"
    },
    {
     "id": "b",
     "text": "UDP is encrypted"
    },
    {
     "id": "c",
     "text": "UDP replies go to a spoofed source without any handshake proving it"
    },
    {
     "id": "d",
     "text": "UDP is faster"
    }
   ],
   "correct": "c",
   "explanation": "TCP's handshake means a spoofed source never completes the connection, so the big response never flows."
  }
 ]
}
```

## Seeing sockets on a host

```bash
ss -tlnp            # TCP listening sockets, numeric, with process (p needs privilege for others' processes)
ss -ulnp            # UDP listening
ss -tan state established
ss -tn dst :443     # connections to port 443
nc -lv 9090         # listen on TCP 9090 (a quick test server)
nc -vz 10.0.0.5 22  # test whether a TCP port is open
nc -u 10.0.0.5 514  # send UDP
```

On an incident, `ss -tanp` answers "what is this box talking to, and which
process?" in seconds: an unknown process with an ESTABLISHED connection to
an odd foreign IP on 4444 or 8443 is the classic reverse shell.

```knowledge-check
{
 "questions": [
  {
   "id": "nho-udp-ss-q1",
   "type": "mcq",
   "prompt": "Which command lists TCP sockets in LISTEN state with numeric ports?",
   "options": [
    {
     "id": "a",
     "text": "ip neigh"
    },
    {
     "id": "b",
     "text": "nc -u"
    },
    {
     "id": "c",
     "text": "ss -tln"
    },
    {
     "id": "d",
     "text": "ss -uan"
    }
   ],
   "correct": "c",
   "explanation": "-t TCP, -l listening, -n numeric."
  }
 ]
}
```
