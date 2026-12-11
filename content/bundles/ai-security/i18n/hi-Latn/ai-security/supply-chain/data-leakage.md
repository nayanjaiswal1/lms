## Personal data kahan leak hota hai

- **Prompt logs:** users emails, card numbers, health details paste karte hain. Poore prompts
  das saal tak log karna ek breach ko dawat dena hai aur DPDP/GDPR tod sakta hai.
- **User data pe training:** models rare strings (keys, phone numbers) **yaad** karke
  ugal sakte hain.
- **Bina access control ka RAG (LLM08):** retriever har document search karta hai, to user
  poochta hai "CEO ki salary kya hai?" aur HR ki file mil jaati hai.
  Retrieval ke waqt *poochne wale user* ki permissions se filter karo.
- **Third-party APIs:** provider ki retention aur training terms check karo.

Controls: store karne se pehle redact karo, retention kam se kam rakho, retriever mein
document ACLs enforce karo, aur high-risk apps ke outputs PII detector se guzaaro.

```knowledge-check
{"questions": [{"id": "ais-dl-rag-q1", "type": "mcq", "prompt": "Ek internal RAG bot kisi bhi employee ke sawaal ka jawab company ke saare documents se deta hai. Sabse bada missing control kya hai?", "options": [{"id": "a", "text": "Caching"}, {"id": "b", "text": "Permission-aware retrieval jo poochne wale user ke access se documents filter kare"}, {"id": "c", "text": "Bada embedding model"}, {"id": "d", "text": "Lamba system prompt"}], "correct": "b", "explanation": "Retrieval ke waqt per-user ACLs ke bina bot access control ko bypass karne ka raasta ban jaata hai."}]}
```
