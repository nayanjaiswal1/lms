## LLM Applications ke liye OWASP Top 10 (2025)

| ID | Risk | Ek line ka example |
|----|------|------------------|
| LLM01 | Prompt Injection | message ya web page mein "Ignore previous instructions..." |
| LLM02 | Sensitive Information Disclosure | bot doosre customers ka data ya prompt ke secrets bata deta hai |
| LLM03 | Supply Chain | backdoor wali model file ya poisoned package |
| LLM04 | Data and Model Poisoning | attacker training ya RAG data mein content daal deta hai |
| LLM05 | Improper Output Handling | model output HTML ki tarah render (XSS) ya SQL/shell ki tarah run |
| LLM06 | Excessive Agency | agent bina checks ke records delete ya email bhej sakta hai |
| LLM07 | System Prompt Leakage | prompt mein chhupe secrets ya business rules nikaal liye jaate hain |
| LLM08 | Vector and Embedding Weaknesses | RAG aise documents lautata hai jo user ko nahi dikhne chahiye |
| LLM09 | Misinformation | confident galat jawab jin pe bharosa kiya gaya |
| LLM10 | Unbounded Consumption | bade prompts / loops cost badhate hain ya service rok dete hain |

**MITRE ATLAS** AI ke liye ATT&CK jaisa matrix hai: reconnaissance, ML model access aur
exfiltration jaise tactics, aur AML.T0051 LLM Prompt Injection aur AML.T0010 ML Supply Chain
Compromise jaisi techniques.

```knowledge-check
{"questions": [{"id": "ais-tm-owasp-q1", "type": "mcq", "prompt": "Chatbot ka jawab innerHTML se page mein daala jaata hai aur ek user usse script tag output karwa leta hai. Ye kaunsa OWASP LLM risk hai?", "options": [{"id": "a", "text": "LLM10 Unbounded Consumption"}, {"id": "b", "text": "LLM03 Supply Chain"}, {"id": "c", "text": "LLM05 Improper Output Handling"}, {"id": "d", "text": "Sirf LLM01 Prompt Injection"}], "correct": "c", "explanation": "Output nikalwana injection hai; jo vulnerability ise XSS banati hai wo output pe bharosa karna hai."}]}
```

## Threat-modelling checklist

Har LLM feature ke liye likho:

1. **Inputs:** prompt ke har text ke tukde ko kaun control karta hai? (user, doosre
   customers, web, emails, upload ki gayi files)
2. **Secrets:** prompt mein kuch aisa hai jo user ko nahi dikhna chahiye?
3. **Tools:** model kya trigger kar sakta hai, kiski permissions se? Kisi bhi irreversible
   cheez ke liye human approval step hai?
4. **Outputs:** model ka output kahan jaata hai - browser, shell, SQL, doosra agent?
5. **Model aur data ki provenance:** model weights aur RAG data kahan se aaye, aur kya
   wo verified hain?
6. **Logging aur cost:** kya personal data wale prompts log hote hain? Rate aur token limits hain?

```knowledge-check
{"questions": [{"id": "ais-tm-check-q1", "type": "mcq", "prompt": "Ek agent tool 'delete_customer(id)' bina confirmation ke call ho sakta hai. Isse kaunsa risk banta hai?", "options": [{"id": "a", "text": "LLM09 Misinformation"}, {"id": "b", "text": "LLM08 Vector weaknesses"}, {"id": "c", "text": "LLM04 Poisoning"}, {"id": "d", "text": "LLM06 Excessive Agency"}], "correct": "d", "explanation": "Irreversible tools ko least privilege aur human approval chahiye."}]}
```
