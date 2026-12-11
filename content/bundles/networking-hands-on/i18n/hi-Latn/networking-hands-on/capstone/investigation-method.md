## Pehle chauda dekho, phir sankara karo

Hazaaron packets wala capture khol ke scroll karna kabhi kaam nahi karta. Pehle statistics
use karo:

```bash
capinfos incident.pcap                                 # duration, packet count
tshark -r incident.pcap -q -z conv,ip                  # kisne kisse kitni baat ki
tshark -r incident.pcap -q -z io,phs                   # protocol hierarchy
tshark -r incident.pcap -T fields -e dns.qry.name -Y dns | sort | uniq -c | sort -n
```

Phir poocho:

1. Kaun **bahut saare ports ya hosts** se baat karta hai? (scanning, lateral movement)
2. Kaunse **clear-text** protocols maujood hain? (FTP, Telnet, HTTP, bina TLS ka SMTP:
   credentials aur data dikhte hain)
3. Kaunse **rare destinations** dikhte hain? (C2, exfiltration)
4. **Is host ke role** ke liye kya ajeeb hai? Database ko kisi naye domain pe DNS
   TXT queries nahi karni chahiye.

```knowledge-check
{"questions": [{"id": "nho-cap-method-q1", "type": "mcq", "prompt": "Anjaan 50,000-packet capture ke saath sabse achha pehla step kya hai?", "options": [{"id": "a", "text": "Pehla TCP stream follow karo"}, {"id": "b", "text": "Conversation aur protocol statistics chala ke outliers dhoondho"}, {"id": "c", "text": "Har packet order mein padho"}, {"id": "d", "text": "DNS traffic delete karo"}], "correct": "b", "explanation": "Statistics batate hain kaun, kya aur kitna; phir tum anomalies mein gehre jaate ho."}]}
```

## Findings se timeline tak

Har finding **time, source, destination, evidence aur matlab** ke saath likho, phir unhe order
mein lagao. Ek typical kahani: ek internal host database scan karta hai (recon), credentials
clear text mein network pe jaate hain (credential access), aur data DNS se bahar nikalta hai
(exfiltration). Har step ko MITRE ATT&CK se map karo (T1046 Network Service Discovery,
T1040 Network Sniffing, T1048 Exfiltration Over Alternative Protocol). SOC teams aur reports
yahi common vocabulary use karte hain.

```knowledge-check
{"questions": [{"id": "nho-cap-attack-q1", "type": "mcq", "prompt": "DNS queries ke through data bahar jaane ko kaunsi ATT&CK technique describe karti hai?", "options": [{"id": "a", "text": "T1110 Brute Force"}, {"id": "b", "text": "T1566 Phishing"}, {"id": "c", "text": "T1048 Exfiltration Over Alternative Protocol"}, {"id": "d", "text": "T1046 Network Service Discovery"}], "correct": "c", "explanation": "DNS, ICMP ya doosre non-primary protocols se exfiltration T1048 hai."}]}
```
