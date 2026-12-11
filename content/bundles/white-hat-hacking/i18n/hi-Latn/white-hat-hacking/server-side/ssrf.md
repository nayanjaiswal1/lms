## Server se apne liye fetch karwana

"URL se import", webhooks, link previews aur PDF generators jaise features **server** se HTTP
requests bhijwaate hain. Agar URL tumhare control mein hai, to request server ke network ke andar se
jaati hai, jahan wo un cheezon tak pahunch sakti hai jahan tum nahi pahunch sakte:

- `http://127.0.0.1:8080/admin`: localhost pe bound admin panels.
- `http://10.0.0.5:9200/`: internal databases aur services.
- `http://169.254.169.254/latest/meta-data/iam/security-credentials/<role>`: **cloud metadata
  service**, jo machine ke temporary cloud credentials de deti hai. 2019 ke Capital One breach mein
  isi se 100 million records expose hue.

SSRF 2021 mein OWASP Top 10 mein apni alag category (A10) ban ke aaya.

```knowledge-check
{"questions": [{"id": "whh-ssrf-what-q1", "type": "mcq", "prompt": "Cloud VM pe 169.254.169.254 pehla SSRF target kyun hai?", "options": [{"id": "a", "text": "Ye default gateway hai"}, {"id": "b", "text": "Ye instance metadata service hai, jo VM ke IAM credentials lauta sakti hai"}, {"id": "c", "text": "Ye public DNS server hai"}, {"id": "d", "text": "Ispe hamesha SSH chalta hai"}], "correct": "b", "explanation": "Metadata credentials se attacker server ke role ki tarah cloud API call kar sakta hai, aksar storage buckets aur databases tak pahunch jaata hai."}]}
```

## Bypasses aur defences

`127.0.0.1` string block karne wale filters in se bypass hote hain: `localhost`, `127.1`, `0`,
`[::1]`, decimal `2130706433`, internal IPs pe resolve hone wale DNS names, **redirects** (ek allowed
external URL jo internal pe 302 kare), aur DNS rebinding (naam check ke waqt public IP pe aur fetch
ke waqt internal pe resolve hota hai).

Saath mein kaam karne wale defences:

- Jahan feature allow kare wahan destination hosts **allowlist** karo (known partners ko webhooks).
- Hostname resolve karo, **resolved IP check karo** private, loopback aur link-local ranges ke
  khilaaf, phir usi exact IP se connect karo; redirects aankh band karke follow mat karo.
- **Network egress controls:** fetcher service internal ranges tak pahunch hi na sake.
- AWS pe **IMDSv2** (PUT se session token zaroori, hop limit 1), ya GCP/Azure pe waise hi
  protections (`Metadata-Flavor` header).

```knowledge-check
{"questions": [{"id": "whh-ssrf-fix-q1", "type": "mcq", "prompt": "App '127.0.0.1' aur 'localhost' wale URLs block karta hai. Kaunsa phir bhi local admin panel tak pahunchta hai?", "options": [{"id": "a", "text": "http://127.1:8080/admin"}, {"id": "b", "text": "https://example.com/"}, {"id": "c", "text": "ftp://example.com"}, {"id": "d", "text": "Koi nahi"}], "correct": "a", "explanation": "127.1 127.0.0.1 ka shorthand hai. String blocklists fail hoti hain; uski jagah resolved IP check karo."}]}
```
