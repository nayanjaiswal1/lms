## UDP: bhejo aur bhool jao

UDP mein na handshake hai, na ordering, na retransmission: bas ports aur ek checksum.
Wahan use hota hai jahan speed reliability se zyaada zaroori hai ya app khud sambhaal leta hai:
DNS, DHCP, NTP, SNMP, syslog, VoIP, games, aur QUIC (HTTP/3).

Security pe asar:

- **Source IP spoofing aasaan hai**: handshake ke bina kuch bhi saabit nahi karta ki
  sender asli hai.
- **Amplification DDoS:** attacker victim ke IP ko source bana ke chhoti requests
  khule UDP services ko bhejta hai, jo bahut bade jawab dete hain
  (DNS ~50x, NTP monlist ~500x, memcached 50,000x tak). Victim doob jaata hai.
  Defence: open resolvers/reflectors mat chalao; ISPs ingress filtering lagate hain
  (BCP 38).
- UDP scanning slow aur confusing hai (open|filtered).

```knowledge-check
{"questions": [{"id": "nho-udp-amp-q1", "type": "mcq", "prompt": "DDoS amplification ke liye UDP services kyun use hoti hain aur TCP services lagbhag kabhi nahi?", "options": [{"id": "a", "text": "TCP mein ports nahi hote"}, {"id": "b", "text": "UDP encrypted hai"}, {"id": "c", "text": "UDP replies spoofed source pe chali jaati hain, koi handshake use saabit nahi karta"}, {"id": "d", "text": "UDP fast hai"}], "correct": "c", "explanation": "TCP handshake ki wajah se spoofed source kabhi connection poora nahi karta, to bada response kabhi jaata hi nahi."}]}
```

## Host pe sockets dekhna

```bash
ss -tlnp            # TCP listening sockets, numeric, process ke saath (doosron ke process ke liye p ko privilege chahiye)
ss -ulnp            # UDP listening
ss -tan state established
ss -tn dst :443     # port 443 ke connections
nc -lv 9090         # TCP 9090 pe suno (jhatpat test server)
nc -vz 10.0.0.5 22  # TCP port khula hai ya nahi, test karo
nc -u 10.0.0.5 514  # UDP bhejo
```

Incident pe `ss -tanp` seconds mein bata deta hai "ye box kisse baat kar raha hai, aur kaunsa
process?": koi anjaan process jiska 4444 ya 8443 pe kisi ajeeb foreign IP se ESTABLISHED
connection hai, wo classic reverse shell hai.

```knowledge-check
{"questions": [{"id": "nho-udp-ss-q1", "type": "mcq", "prompt": "Kaunsi command LISTEN state wale TCP sockets numeric ports ke saath dikhati hai?", "options": [{"id": "a", "text": "ip neigh"}, {"id": "b", "text": "nc -u"}, {"id": "c", "text": "ss -tln"}, {"id": "d", "text": "ss -uan"}], "correct": "c", "explanation": "-t TCP, -l listening, -n numeric."}]}
```
