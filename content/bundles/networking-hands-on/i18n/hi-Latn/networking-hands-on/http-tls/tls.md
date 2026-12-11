## TLS tumhe kya deta hai

TLS TCP ko teen guarantees mein lapet deta hai:

1. **Confidentiality:** chupke se sunne wale ko ciphertext dikhta hai.
2. **Integrity:** chhed-chhaad pakdi jaati hai.
3. **Authentication:** server saabit karta hai ki jo naam tumne maanga wo usi ka hai,
   ek **certificate** se jo tumhare system ke trusted CA ne sign kiya hai.

TLS 1.3 mein handshake ek round trip ka hai: client supported ciphers aur key share bhejta hai,
server apna key share, certificate aur signature lautata hai, aur dono session keys nikaalte hain
(ECDHE **forward secrecy** deta hai: baad mein server key chori ho jaaye to bhi purana
traffic decrypt nahi hota).

Dhyaan do ki **SNI** (server name) aur destination IP dikhte rehte hain,
to network dekhne wale ko phir bhi pata hota hai ki tum kaunsi site pe gaye.

```knowledge-check
{"questions": [{"id": "nho-tls-fs-q1", "type": "mcq", "prompt": "Forward secrecy kisko protect karti hai?", "options": [{"id": "a", "text": "Server ko DDoS se"}, {"id": "b", "text": "Pehle record kiye gaye sessions ko, chahe server ki private key baad mein chori ho jaaye"}, {"id": "c", "text": "Certificate ko expire hone se"}, {"id": "d", "text": "DNS lookups ko"}], "correct": "b", "explanation": "Ephemeral key exchange ka matlab har session key long-term key se kabhi nikaali hi nahi ja sakti thi."}]}
```

## Certificates padhna aur check karna

Certificate ek **subject** (`subjectAltName` mein naam) ko public key se jodta hai,
jise ek **issuer** sign karta hai. Browsers check karte hain: dates valid hain, naam match hota hai,
aur trusted root CA tak chain hai.

```bash
openssl s_client -connect shop.example:443 -servername shop.example </dev/null \
  | openssl x509 -noout -subject -issuer -dates -ext subjectAltName
curl -v https://shop.example 2>&1 | grep -E "SSL connection|subject|issuer|expire"
```

Assessment mein kya report karna hai:

- expired, self-signed ya galat naam wale certificates;
- TLS 1.0/1.1 ya weak ciphers abhi bhi enabled (`nmap --script ssl-enum-ciphers`
  ya `testssl.sh`);
- HSTS missing.

Certificate error ko code mein `curl -k` ya `verify=False` se **kabhi** theek mat karo:
isse TLS beech mein baithe kisi bhi aadmi ke liye encryption ban jaata hai. Uski jagah sahi CA
(`--cacert`) jodo.

```knowledge-check
{"questions": [{"id": "nho-tls-k-q1", "type": "mcq", "prompt": "Ek developer certificate error ko requests.get(url, verify=False) se 'theek' karta hai. Risk kya hai?", "options": [{"id": "a", "text": "Kuch nahi, data abhi bhi encrypted hai"}, {"id": "b", "text": "Cookies drop ho jaati hain"}, {"id": "c", "text": "Koi bhi man in the middle apna certificate dikha ke traffic padh ya badal sakta hai"}, {"id": "d", "text": "Request slow ho jaati hai"}], "correct": "c", "explanation": "Authentication ke bina encryption sirf passive eavesdroppers se bachata hai."}]}
```
