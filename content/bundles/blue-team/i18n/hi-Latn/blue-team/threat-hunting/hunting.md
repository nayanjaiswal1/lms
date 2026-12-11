## Hunting vs alerting

Alerts known patterns ka intezaar karte hain. **Hunting** ek hypothesis se shuru hoti hai ("infected
host regular intervals pe ghar call karega") aur data mein use dhoondhti hai. Kaamyaab hunt ek
nayi detection ban jaati hai.

**Zeek** raw traffic ko structured logs mein badalta hai: `conn.log` mein har connection ki ek line
(kaun, kisse, port, duration, bytes), saath mein `dns.log`, `http.log`, `ssl.log` aur bhi.
Har jagah TLS hone pe bhi ye metadata behaviour dikha deta hai.

```bash
grep -v '^#' conn.log | cut -f3,5 | sort | uniq -c | sort -rn | head    # top talkers
zeek-cut id.orig_h id.resp_h orig_bytes < conn.log                       # zeek-cut installed ho to
```

```knowledge-check
{"questions": [{"id": "bt-hunt-zeek-q1", "type": "mcq", "prompt": "Saara traffic TLS-encrypted hai. Zeek conn.log hunter ko phir bhi kya dikha sakta hai?", "options": [{"id": "a", "text": "User passwords"}, {"id": "b", "text": "Kuch kaam ka nahi"}, {"id": "c", "text": "Kisne kisse, kab, kitni der aur kitne bytes baat ki"}, {"id": "d", "text": "Decrypted page content"}], "correct": "c", "explanation": "Metadata beaconing, exfiltration volume aur ajeeb destinations dikha deta hai."}]}
```

## Teen classic hunts

1. **Beaconing (C2):** ek host se ek external destination tak bahut saare connections, regular
   gaps aur milte-julte sizes ke saath. Gaps ka standard deviation naapo; insaan irregular hote
   hain, implants nahi.
2. **DNS tunnelling:** lambe, random jaise labels, ek domain ke neeche bahut saare unique
   subdomains, bahut saari TXT queries.
3. **Volume se exfiltration:** kisi external address pe asaamaanya roop se bada `orig_bytes`
   (upload), khaaskar office hours ke baad ya aise server se jo normally sirf receive karta hai.

Malicious bolne se pehle hamesha context check karo: update services, backup jobs aur
monitoring agents bhi beacon karte hain. Unhe soch-samajh ke allowlist karo.

```knowledge-check
{"questions": [{"id": "bt-hunt-beacon-q1", "type": "mcq", "prompt": "Kaunsa pattern C2 beacon ka sabse achha ishaara hai?", "options": [{"id": "a", "text": "Ek bada download"}, {"id": "b", "text": "Bahut saari popular sites se bahut saare connections"}, {"id": "c", "text": "google.com ki DNS queries"}, {"id": "d", "text": "Ek external IP se har ~60s pe connections, bahut kam variance aur milte-julte byte counts ke saath"}], "correct": "d", "explanation": "Regular, kam variance wale, chhote, baar-baar ke connections machine chalaati hai."}]}
```
