## CVSS: severity ko ek jaisa score karna

**Common Vulnerability Scoring System** bug ke facts ko 0-10 score mein badalta hai. v3.1 base metrics:

| Metric | Values | Sawaal |
|--------|--------|----------|
| AV Attack Vector | N network, A adjacent, L local, P physical | kahan se? |
| AC Attack Complexity | L low, H high | khaas conditions chahiye? |
| PR Privileges Required | N none, L low, H high | account chahiye? |
| UI User Interaction | N none, R required | kya victim ko click karna padega? |
| S Scope | U unchanged, C changed | kya impact security boundary paar karta hai? (XSS: server bug, browser impact) |
| C / I / A | H, L, N | confidentiality, integrity, availability impact |

Ratings: 0.1-3.9 **Low**, 4.0-6.9 **Medium**, 7.0-8.9 **High**, 9.0-10.0 **Critical**. FIRST ke
official calculator (first.org/cvss/calculator/3.1) se calculate karo. CVSS v4.0 (2023) ise aur
nikharta hai, aur kai programs ab dono maante hain; zyaadatar reports aur NVD abhi bhi v3.1 use
karte hain.

Common examples:

- Unauthenticated SQLi poore DB access ke saath:
  `AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H` = **9.8**
- Doosre users ka data padhne wala IDOR:
  `AV:N/AC:L/PR:L/UI:N/S:U/C:H/I:N/A:N` = **6.5**
- Stored XSS: `AV:N/AC:L/PR:L/UI:R/S:C/C:L/I:L/A:N` = **5.4**

```knowledge-check
{"questions": [{"id": "whh-cvss-metric-q1", "type": "mcq", "prompt": "Ek bug sirf wahi exploit kar sakta hai jo pehle se normal user ki tarah logged in hai. Kaunsa metric ise pakadta hai?", "options": [{"id": "a", "text": "PR:L"}, {"id": "b", "text": "UI:R"}, {"id": "c", "text": "AV:L"}, {"id": "d", "text": "AC:H"}], "correct": "a", "explanation": "Privileges Required: Low = ek aam account. UI victim ke kuch karne ke baare mein hai; AV:L matlab machine ka local access."}]}
```

## Achhi report ki banawat

1. **Executive summary** (ek page, bina jargon): overall risk, business ki bhasha mein 2-3 sabse
   zaroori problems, aur mukhya recommendation.
2. **Scope aur method:** kya test hua, kab, kahan se, kis access ke saath, aur kya scope ke bahar tha.
3. **Findings**, sabse severe pehle. Har ek mein:
   - Title (kya aur kahan): "/login mein SQL injection authentication bypass allow karta hai"
   - CVSS vector ke saath severity
   - Description: kamzori kya hai
   - **Evidence / reproduce karne ke steps:** exact requests, screenshots, itna ki engineer minutes
     mein reproduce kar le
   - **Impact:** is client ke context mein attacker ko kya milta hai
   - **Remediation:** ek khaas fix, references ke saath (OWASP cheat sheet)
4. **Appendices:** tools, raw scan output, use kiye test accounts.

Niyam: evidence mein secrets aur personal data **redact** karo; facts likho, blame nahi; jo impact
tumne demonstrate nahi kiya wo kabhi mat gadho.

```knowledge-check
{"questions": [{"id": "whh-report-parts-q1", "type": "mcq", "prompt": "Executive summary kiske liye likhi jaati hai?", "options": [{"id": "a", "text": "Bugs theek karne wale developers ke liye"}, {"id": "b", "text": "Decision makers ke liye jinhe technical detail ke bina business risk aur priorities chahiye"}, {"id": "c", "text": "Doosre pentesters ke liye"}, {"id": "d", "text": "Sirf auditors ke liye"}], "correct": "b", "explanation": "Engineers findings section padhte hain; summary leadership ko budget aur priority tay karne deti hai."}]}
```

## Bug bounty reports

Bug bounty triagers saikdon reports padhte hain. Apni wali aasaan banao: saaf title, har report mein
ek vulnerability, numbered reproduction steps, thos impact statement, aur chhota proof (apne test
accounts, doosre users ka data nahi). Duplicates aur "no impact" reports sabse common rejections
hain: submit karne se pehle program ki out-of-scope list check karo (self-XSS, bina impact ke missing
headers, non-sensitive forms pe rate limiting).

```knowledge-check
{"questions": [{"id": "whh-report-bounty-q1", "type": "mcq", "prompt": "Kaunsi bug bounty report sabse jaldi accept hone ki sambhavna rakhti hai?", "options": [{"id": "a", "text": "'Tumhari site hackable hai, paise do to bataunga'"}, {"id": "b", "text": "Apne do test accounts se numbered steps aur saaf impact statement wala ek IDOR"}, {"id": "c", "text": "30 missing security headers ki list"}, {"id": "d", "text": "Automated scanner ka poora PDF output"}], "correct": "b", "explanation": "Reproducible, impactful, scope mein aur ethical. Pehla extortion hai; baaki aksar informational ya out of scope hote hain."}]}
```
