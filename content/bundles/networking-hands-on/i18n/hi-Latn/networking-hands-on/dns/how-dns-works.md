## Naam se address tak

Jab tum `shop.example` kholte ho, tumhari machine ek **recursive resolver** se poochti hai
(tumhare ISP ka, 1.1.1.1, 8.8.8.8 ya company ka). Agar resolver ke paas cached jawab nahi hai,
to wo hierarchy mein chalta hai:

1. **root** server: "`.example` ke servers se poocho";
2. **TLD** server: "`ns1.shop.example` se poocho";
3. **authoritative** server: "shop.example 203.0.113.80 hai".

Resolver record ke **TTL** (seconds) tak jawab cache karta hai aur lauta deta hai.
Queries aam taur pe UDP port 53 use karti hain; bade jawab aur zone transfers TCP 53 use karte hain.

```knowledge-check
{"questions": [{"id": "nho-dns-res-q1", "type": "mcq", "prompt": "shop.example ka asli, official jawab kis server ke paas hota hai?", "options": [{"id": "a", "text": "shop.example ka authoritative name server"}, {"id": "b", "text": "Root server"}, {"id": "c", "text": "Tumhare laptop ki hosts file"}, {"id": "d", "text": "Recursive resolver"}], "correct": "a", "explanation": "Root aur TLD sirf aage bhejte hain; recursive resolver sirf wahi cache karta hai jo authoritative server ne bola."}]}
```

## Record types

| Type | Kya rakhta hai |
|------|-------|
| A / AAAA | IPv4 / IPv6 address |
| CNAME | doosre naam ka alias |
| MX | mail server, preference number ke saath (kam wala jeetta hai) |
| TXT | free text: SPF, DKIM, domain verification tokens |
| NS | zone ke authoritative servers |
| SOA | zone metadata: primary server, admin, serial, timers |
| PTR | reverse lookup: IP se naam |

```bash
dig shop.example A +short
dig shop.example MX
dig -x 203.0.113.80          # reverse (PTR)
dig @1.1.1.1 shop.example    # kisi khaas server se poocho
```

```knowledge-check
{"questions": [{"id": "nho-dns-types-q1", "type": "mcq", "prompt": "Kaunsa record doosre mail servers ko batata hai ki kaunse hosts domain ke liye email bhej sakte hain?", "options": [{"id": "a", "text": "SOA record"}, {"id": "b", "text": "SPF wala TXT record (v=spf1 ...)"}, {"id": "c", "text": "MX record"}, {"id": "d", "text": "PTR record"}], "correct": "b", "explanation": "MX batata hai domain ka mail kahan deliver karna hai; TXT mein SPF batata hai kaun bhej sakta hai."}]}
```
