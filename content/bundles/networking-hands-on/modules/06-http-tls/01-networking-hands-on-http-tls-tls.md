---
kind: lesson
stable_key: networking-hands-on/http-tls/tls
course: networking-hands-on
section: http-tls
section_title: 'Chapter 6: HTTP and TLS'
section_position: 6
title: TLS and Certificates
position: 1
estimated_minutes: 25
source:
  - RFC 8446 TLS 1.3
  - RFC 5280 X.509 Certificate and CRL Profile
  - Mozilla Server Side TLS guidelines
---

## What TLS gives you

TLS wraps TCP in three guarantees:

1. **Confidentiality:** an eavesdropper sees ciphertext.
2. **Integrity:** tampering is detected.
3. **Authentication:** the server proves it owns the name you asked for,
   using a **certificate** signed by a CA your system trusts.

In TLS 1.3 the handshake is one round trip: the client sends supported
ciphers and a key share, the server answers with its key share, certificate
and a signature, and both derive session keys (ECDHE gives **forward
secrecy**: stealing the server key later doesn't decrypt old traffic).

Note that the **SNI** (server name) and the destination IP remain visible,
so a network observer still knows which site you visited.

```knowledge-check
{
 "questions": [
  {
   "id": "nho-tls-fs-q1",
   "type": "mcq",
   "prompt": "What does forward secrecy protect?",
   "options": [
    {
     "id": "a",
     "text": "The server from DDoS"
    },
    {
     "id": "b",
     "text": "Past recorded sessions, even if the server's private key is stolen later"
    },
    {
     "id": "c",
     "text": "The certificate from expiring"
    },
    {
     "id": "d",
     "text": "DNS lookups"
    }
   ],
   "correct": "b",
   "explanation": "Ephemeral key exchange means each session key was never derivable from the long-term key."
  }
 ]
}
```

## Reading and checking certificates

A certificate binds a **subject** (names in `subjectAltName`) to a public key,
signed by an **issuer**. Browsers check: valid dates, the name matches, and a
chain up to a trusted root CA.

```bash
openssl s_client -connect shop.example:443 -servername shop.example </dev/null \
  | openssl x509 -noout -subject -issuer -dates -ext subjectAltName
curl -v https://shop.example 2>&1 | grep -E "SSL connection|subject|issuer|expire"
```

What to report in an assessment:

- expired, self-signed or wrong-name certificates;
- TLS 1.0/1.1 or weak ciphers still enabled (`nmap --script ssl-enum-ciphers`
  or `testssl.sh`);
- missing HSTS.

**Never** fix a certificate error with `curl -k` or `verify=False` in code:
that turns TLS into encryption to whoever is in the middle. Add the right CA
(`--cacert`) instead.

```knowledge-check
{
 "questions": [
  {
   "id": "nho-tls-k-q1",
   "type": "mcq",
   "prompt": "A developer 'fixes' a certificate error with requests.get(url, verify=False). What is the risk?",
   "options": [
    {
     "id": "a",
     "text": "Nothing, the data is still encrypted"
    },
    {
     "id": "b",
     "text": "Cookies are dropped"
    },
    {
     "id": "c",
     "text": "Any man in the middle can present their own certificate and read or change the traffic"
    },
    {
     "id": "d",
     "text": "The request becomes slower"
    }
   ],
   "correct": "c",
   "explanation": "Encryption without authentication protects you only from passive eavesdroppers."
  }
 ]
}
```
