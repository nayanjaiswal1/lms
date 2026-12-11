## Ek realistic raasta

| Stage | Practice | Certification |
|-------|----------|---------------|
| Foundations | Networking for Security (Part 1), Linux, Python | CompTIA Security+ |
| Junior pentester | PortSwigger Web Security Academy (free), TryHackMe Jr Penetration Tester, HTB Starting Point aur easy boxes | eJPT ya HTB CPTS |
| Professional | HTB / Proving Grounds medium boxes, Active Directory labs, write-ups | OSCP+ (job market ka gold standard) |
| Specialise | Web (OSWE, BSCP), cloud (AWS/Azure security), AD/red team (CRTP, CRTO), mobile, AI security (Part 4) | |

India mein entry roles ke title hote hain *Security Analyst*, *VAPT Engineer*, *Application Security
Engineer* aur *SOC Analyst L1*. CERT-In empanelled auditors aur badi consulting firms VAPT engineers
bade paimaane pe hire karti hain; product companies AppSec engineers hire karti hain, jo security mein
aane wale developers ke liye sahi baithta hai.

```knowledge-check
{"questions": [{"id": "whh-career-path-q1", "type": "mcq", "prompt": "Tum developer ho aur security mein sabse tez credible move chahte ho. Kaunsa raasta sabse sahi hai?", "options": [{"id": "a", "text": "Fundamentals chhodo aur mehenga red team course kharido"}, {"id": "b", "text": "PortSwigger Academy plus web/AppSec focus, write-ups aur secure-code fixes publish karo, phir practical cert"}, {"id": "c", "text": "Sirf multiple-choice certificates jama karo"}, {"id": "d", "text": "Bina bounty program wali sites pe bugs dhoondhna shuru karo"}], "correct": "b", "explanation": "AppSec un cheezon pe banta hai jo developers pehle se jaante hain; hands-on proof certificate lists ko harata hai, aur bina permission testing illegal hai."}]}
```

## Sirf certificates nahi, proof banao

- **Write-ups:** har retired HTB/THM box ya lab jo tum solve karo, uspe chhota blog post: recon, bug,
  fix. Hiring managers ye padhte hain.
- **GitHub:** chhote tools (scanner script, CVSS helper), aur open source projects mein secure-code fixes.
- **Bug bounty:** ek bhi valid, achhi likhi report mazboot signal hai.
- **CTFs:** team events (CTFtime.org) speed aur chaudai sikhate hain.

Interview ke pakke sawaal: fixes ke saath OWASP Top 10, TCP handshake aur scan types, login page kaise
test karoge, SQLi/XSS/CSRF/SSRF/IDOR ke farak, ek example ka CVSS scoring, tumhare solve kiye ek box
ka walkthrough, aur scope aur aisa data jo tumhe nahi dekhna chahiye tha usse kaise nipatte ho.

```knowledge-check
{"questions": [{"id": "whh-career-proof-q1", "type": "mcq", "prompt": "Interviewer poochhta hai ki login page kaise test karoge. Kaunsa jawab professional maturity dikhata hai?", "options": [{"id": "a", "text": "sqlmap aur hydra full speed pe chalao"}, {"id": "b", "text": "Pehle scope aur lockout rules confirm karo, phir injection, enumeration, brute-force protection, session handling, MFA aur password reset logic check karo, aur evidence ke saath report karo"}, {"id": "c", "text": "admin/admin try karo"}, {"id": "d", "text": "Sirf check karo ki HTTPS use hota hai ya nahi"}], "correct": "b", "explanation": "Pehle scope aur safety, phir structured checklist, phir evidence-based reporting."}]}
```
