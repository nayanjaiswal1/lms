## Security engineer ke liye governance kyun zaroori hai

Companies mein zyaadatar AI security ka kaam ek policy sawaal se shuru hota hai: *kya hume ye
model, is data ke saath, is faisle ke liye use karne ki ijaazat hai?* Tumse controls ko
frameworks se map karne ko kaha jaayega, to unka dhaancha pata hona chahiye.

| Framework | Ye kya hai | Kis kaam ka |
|-----------|-----------|------------|
| **NIST AI RMF** | voluntary US framework: Govern, Map, Measure, Manage; saath mein Generative AI Profile (NIST AI 600-1) | AI risk programme ka dhaancha banana |
| **ISO/IEC 42001** | certify hone wala AI management system standard (AI ke liye ISO 27001 jaisa) | audits, customer assurance |
| **EU AI Act** | kaanoon: risk tiers (prohibited, high-risk, limited, minimal) aur general-purpose AI models ki duties | EU mein use hone wala koi bhi product |
| **India: DPDP Act 2023 + MeitY AI governance guidelines** | personal-data duties (consent, purpose limitation, breach notice) aur principles-based AI guidance | personal data sambhaalne wale Indian products |
| **OWASP LLM Top 10 / MITRE ATLAS** | technical risk lists aur attack knowledge | threat models aur tests |

```knowledge-check
{"questions": [{"id": "ais-gov-rmf-q1", "type": "mcq", "prompt": "NIST AI RMF ke chaar functions kaunse hain?", "options": [{"id": "a", "text": "Identify, Protect, Detect, Respond"}, {"id": "b", "text": "Plan, Do, Check, Act"}, {"id": "c", "text": "Collect, Train, Deploy, Monitor"}, {"id": "d", "text": "Govern, Map, Measure, Manage"}], "correct": "d", "explanation": "Identify/Protect/Detect/Respond/Recover Cybersecurity Framework hai; AI RMF Govern, Map, Measure, Manage use karta hai."}]}
```

## Secure AI lifecycle

1. **Design:** threat model, data classification, tay karo ki model kya kabhi nahi chhooega.
2. **Build:** pinned aur scanned models, secrets prompts se bahar, code mein tool policies,
   output handling.
3. **Test:** CI mein red-team suite aur evals (chapter 5).
4. **Deploy:** rate aur cost limits, redaction ke saath logging, kill switch.
5. **Operate:** monitoring aur alerts, AI incidents (prompt leak, harmful output, agent misuse)
   ke runbooks, aur model badalne pe dobara evaluation.

```knowledge-check
{"questions": [{"id": "ais-gov-life-q1", "type": "mcq", "prompt": "Tumhara provider API ke peeche ka model chupchaap upgrade kar deta hai. Kaunsa lifecycle step nayi kamzoriyaan pakadta hai?", "options": [{"id": "a", "text": "Original design review"}, {"id": "b", "text": "Rate limiting"}, {"id": "c", "text": "Privacy policy"}, {"id": "d", "text": "Model change pe evaluation aur red-team suite dobara chalana"}], "correct": "d", "explanation": "Model changes code changes hain; unhe dobara test karo."}]}
```
