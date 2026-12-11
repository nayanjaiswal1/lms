---
kind: lesson
stable_key: ai-security/supply-chain/data-leakage
course: ai-security
section: supply-chain
section_title: 'Chapter 4: Model Supply Chain, Poisoning and Data Leakage'
section_position: 4
title: Sensitive Data in Prompts, Logs and Embeddings
position: 1
estimated_minutes: 20
source:
  - OWASP LLM02:2025 Sensitive Information Disclosure
  - OWASP LLM08:2025 Vector and Embedding Weaknesses
  - India Digital Personal Data Protection Act 2023
---

## Where personal data leaks

- **Prompt logs:** users paste emails, card numbers, health details. Logging
  full prompts for ten years creates a breach waiting to happen and may
  violate DPDP/GDPR.
- **Training on user data:** models can **memorise** and regurgitate rare
  strings (keys, phone numbers).
- **RAG without access control (LLM08):** the retriever searches every
  document, so a user asks "what's the CEO's salary?" and gets HR's file.
  Filter by the *requesting user's* permissions at retrieval time.
- **Third-party APIs:** check the provider's retention and training terms.

Controls: redact before storing, minimise retention, enforce document ACLs
in the retriever, and run outputs through a PII detector for high-risk apps.

```knowledge-check
{
 "questions": [
  {
   "id": "ais-dl-rag-q1",
   "type": "mcq",
   "prompt": "An internal RAG bot answers any employee's question using all company documents. What is the main control missing?",
   "options": [
    {
     "id": "a",
     "text": "Caching"
    },
    {
     "id": "b",
     "text": "Permission-aware retrieval that filters documents by the asking user's access"
    },
    {
     "id": "c",
     "text": "A larger embedding model"
    },
    {
     "id": "d",
     "text": "A longer system prompt"
    }
   ],
   "correct": "b",
   "explanation": "Without per-user ACLs at retrieval time, the bot becomes a way around access control."
  }
 ]
}
```
