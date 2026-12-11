## Ports: data kis program ko milega

IP packet ko host tak pahunchata hai; **port** (0-65535) use program tak.
Ek connection **5-tuple** se pehchaana jaata hai: protocol, source IP, source
port, destination IP, destination port.

- 0-1023 **well-known** (22 SSH, 25 SMTP, 53 DNS, 80 HTTP, 443 HTTPS,
  445 SMB, 3389 RDP); Linux pe inhe bind karne ke liye root chahiye.
- 1024-49151 registered (3306 MySQL, 5432 PostgreSQL, 6379 Redis, 8080).
- 49152-65535 ephemeral: client side ke liye OS khud chunta hai.

```knowledge-check
{"questions": [{"id": "nho-tcp-ports-q1", "type": "mcq", "prompt": "Jab browser https://shop.example se connect hota hai, to aam taur pe kaunsa port random hota hai?", "options": [{"id": "a", "text": "Koi nahi, TCP mein ports nahi hote"}, {"id": "b", "text": "Tumhari machine ka source port"}, {"id": "c", "text": "Destination port 443"}, {"id": "d", "text": "Dono hamesha 443 hote hain"}], "correct": "b", "explanation": "Client ephemeral source port use karta hai; server well-known destination port pe sunta hai."}]}
```

## Three-way handshake aur flags

TCP reliable aur ordered hai. Data chalne se pehle:

```
client -> server  SYN        seq=1000          "baat karni hai, mere numbers 1000 se shuru"
server -> client  SYN, ACK   seq=5000 ack=1001 "theek hai, mere 5000 se, tumhare mil gaye"
client -> server  ACK        ack=5001          "tumhare mil gaye"
```

Flags jo har capture mein padhoge:

| Flag | Matlab |
|------|--------|
| SYN | connection shuru karo |
| ACK | ek number tak ka data mil gaya |
| PSH | ye data abhi application ko de do |
| FIN | mera bhejna khatam (graceful close) |
| RST | abort: aisa koi connection nahi / yahan koi sun nahi raha |

Port scanner jawab aise padhta hai:

- SYN -> **SYN-ACK**: port **open**.
- SYN -> **RST**: port **closed** (host reachable hai, koi sun nahi raha).
- SYN -> **kuch nahi** (OS SYN ko 1s, 2s, 4s... baad retransmit karta hai):
  firewall ne **filtered** kiya.

```knowledge-check
{"questions": [{"id": "nho-tcp-flags-q1", "type": "mcq", "prompt": "Tum port 3389 pe SYN bhejte ho aur RST/ACK milta hai. Kya nateeja nikaaloge?", "options": [{"id": "a", "text": "RDP open hai"}, {"id": "b", "text": "Firewall ne packet chupchaap drop kar diya"}, {"id": "c", "text": "Host down hai"}, {"id": "d", "text": "Host up hai par 3389 pe koi nahi sun raha"}], "correct": "d", "explanation": "RST saaf bolta hai 'yahan koi listener nahi'. Firewall drop se khamoshi milti hai."}]}
```

## States, SYN floods aur resets

`ss -tan` socket states dikhata hai: `LISTEN`, `SYN-SENT`, `SYN-RECV`,
`ESTABLISHED`, `FIN-WAIT`, `TIME-WAIT`, `CLOSE-WAIT`.

- **SYN flood:** attackers bahut saare SYN bhejte hain (aksar spoofed IPs se) aur handshake
  kabhi poora nahi karte, jisse server ki half-open queue (`SYN-RECV`) bhar jaati hai.
  Defence: **SYN cookies** (`net.ipv4.tcp_syncookies=1`), rate limiting,
  upstream DDoS protection.
- **RST injection:** raaste mein baitha attacker (ya censor) fake RST bana ke connection
  maar deta hai; iske liye use sequence number window guess karni padti hai.
- Bahut saare `CLOSE-WAIT` ka matlab *tumhara* app sockets close nahi kar raha: bug hai,
  attack nahi.

```knowledge-check
{"questions": [{"id": "nho-tcp-syn-q1", "type": "mcq", "prompt": "ss random IPs se hazaaron SYN-RECV connections dikhata hai aur asli users connect nahi kar paa rahe. Kya ho raha hai?", "options": [{"id": "a", "text": "App file handles leak kar raha hai (CLOSE-WAIT)"}, {"id": "b", "text": "DNS down hai"}, {"id": "c", "text": "SYN flood half-open connection queue bhar raha hai"}, {"id": "d", "text": "Normal traffic"}], "correct": "c", "explanation": "Kabhi poore na hone wale handshakes SYN-RECV mein jama hote hain; SYN cookies standard kernel defence hai."}]}
```
