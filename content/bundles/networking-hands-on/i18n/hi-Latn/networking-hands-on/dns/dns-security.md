## Recon: DNS kya kya bata deta hai

- **Subdomains** attack surface dikhate hain: `vpn.`, `jenkins.`, `staging.`.
  Certificate transparency logs (crt.sh) har us subdomain ki list rakhte hain jise kabhi
  TLS certificate mila.
- **TXT/SPF** batata hai company kaunse providers use karti hai (Google Workspace,
  SendGrid).
- **Zone transfer (AXFR):** secondary DNS servers ke liye bani request jo poora zone copy
  kar deti hai. Agar server ye kisi ko bhi karne de, to tumhe har record mil jaata hai,
  internal names aur private IPs bhi. Ise sirf authorised scope ke andar test karo:

```bash
dig @ns1.target.example target.example AXFR
```

Defence: AXFR sirf secondary servers ke IPs se (ya TSIG keys ke saath) allow karo,
aur public zones mein internal hostnames publish mat karo (split-horizon DNS).

```knowledge-check
{"questions": [{"id": "nho-dns-axfr-q1", "type": "mcq", "prompt": "Company ke public name server se zone transfer jenkins aur db-backup ko 10.x addresses ke saath lauta deta hai. Do problems kya hain?", "options": [{"id": "a", "text": "DNS UDP use karta hai"}, {"id": "b", "text": "TTL bahut lamba hai"}, {"id": "c", "text": "Kuch nahi, private IPs reachable nahi hain"}, {"id": "d", "text": "AXFR sabke liye khula hai, aur internal hosts public zone mein listed hain"}], "correct": "d", "explanation": "Ye leak internal targets ka naksha de deta hai; AXFR permission aur internal names alag karna, dono theek karo."}]}
```

## DNS ke through attacks

- **Spoofing / cache poisoning:** resolver ke cache mein daale gaye fake jawab users ko
  attacker ke IP pe bhej dete hain. **DNSSEC** records sign karta hai taaki resolvers
  nakli jawab reject kar sakein.
- **Tunnelling / exfiltration:** malware data ko subdomains mein encode karta hai
  (`aGVsbG8.x.evil.example`) kyunki lagbhag har network se DNS bahar jaane diya jaata hai.
  Detection: lambe random labels, ek domain pe bahut zyaada queries,
  bahut saari TXT queries.
- **Subdomain takeover:** ek CNAME kisi deleted cloud resource ki taraf point karta hai
  (`shop.herokuapp.com`); attacker wo naam claim karke tumhare subdomain pe apna content
  dikhata hai. Defence: latakte (dangling) records hatao.
- **Privacy:** classic DNS plaintext hai; DoH/DoT ise encrypt karte hain (jisse ye corporate
  monitoring se bhi chhup jaata hai - defenders ke liye asli trade-off).

```knowledge-check
{"questions": [{"id": "nho-dns-tunnel-q1", "type": "mcq", "prompt": "DNS logs mein kaunsa pattern data exfiltration ki taraf sabse zyaada ishaara karta hai?", "options": [{"id": "a", "text": "Ek akela MX lookup"}, {"id": "b", "text": "Chhote TTL wali queries"}, {"id": "c", "text": "Ek kam dikhne wale domain ke lambe random jaise subdomains ki hazaaron queries"}, {"id": "d", "text": "google.com ki bahut saari A queries"}], "correct": "c", "explanation": "Encoded data lambe high-entropy labels banata hai, jo attacker ke control wale ek domain pe jama hote hain."}]}
```
