## Indicators aur Pyramid of Pain

Threat intelligence doosron ke incidents ko tumhari detections mein badalti hai. Saare
indicators barabar nahi hote. **Pyramid of Pain** unhe is hisaab se rank karta hai ki detect hone
pe attacker ko kitna dard hota hai:

```
          TTPs (behaviour)          <- attackers ke liye badalna sabse mushkil
        Tools
      Network/host artefacts (user agents, file paths, registry keys)
    Domain names
  IP addresses
Hash values                         <- badalna bachchon ka khel
```

Feeds se hashes aur IPs block karo (sasta aur fast), par **behaviour** detect karne mein mehnat
lagao (Word se encoded PowerShell, beacon timing, naye UID-0 accounts), jo attacker ke infrastructure
badalne ke baad bhi kaam karta rehta hai.

Intel **STIX** objects ke roop mein **TAXII** feeds pe share hoti hai, MISP aur OpenCTI jaise
platforms mein. Indian organisations ko **CERT-In** aur sector CSIRTs se advisories bhi milti hain.

```knowledge-check
{"questions": [{"id": "bt-ti-pyramid-q1", "type": "mcq", "prompt": "Pyramid of Pain ke hisaab se kaunsi detection attacker ko sabse zyaada dard deti hai?", "options": [{"id": "a", "text": "Ek domain block karna"}, {"id": "b", "text": "Unki techniques aur behaviour detect karna"}, {"id": "c", "text": "Ek file hash block karna"}, {"id": "d", "text": "Ek IP address block karna"}], "correct": "b", "explanation": "Behaviour badalna mehnga hai; hashes aur IPs rotate karna aasaan hai."}]}
```

## Hardening jo is course ke incidents rokti

| Is course ka incident | Hardening |
|-------------------------|-----------|
| SSH password brute force | `PasswordAuthentication no`, sirf keys, fail2ban, admin ke liye VPN |
| Web shell upload | uploads web root ke bahar rakho, execution band karo, type validate karo |
| Word se encoded PowerShell | Office child processes block karo (ASR rules), constrained language mode, macro policy |
| Naya domain admin | tiered admin model, privileged group changes pe alert, MFA |
| C2 beacon aur DNS tunnel | egress filtering, DNS resolvers se force karo, jahan kaanooni ho wahan TLS inspection wala proxy |

**CIS Controls** aur **CIS Benchmarks** prioritised, check ho sakne wali hardening lists dete hain;
**MITRE D3FEND** defensive techniques ko un ATT&CK techniques se map karta hai jinka wo jawab hain.

```knowledge-check
{"questions": [{"id": "bt-ti-hard-q1", "type": "mcq", "prompt": "Chapter 2 mein deploy account ka compromise kaunsi ek setting rok deti?", "options": [{"id": "a", "text": "Lamba log retention"}, {"id": "b", "text": "SSH password authentication band karna"}, {"id": "c", "text": "SSH port badalna"}, {"id": "d", "text": "IPv6 enable karna"}], "correct": "b", "explanation": "Password auth ke bina passwords guess karne se kuch nahi milta."}]}
```
