## Jab text buttons daba sakta hai

Agent ka model decide karta hai ki kaunsa tool call karna hai, par uske context ka text us
faisle ko mod deta hai. To har tool us har insaan ki pahunch mein hai jo agent ke saamne text
rakh sakta hai. Excessive agency teen tarah ki hoti hai:

- **Excessive functionality:** agent ke paas aise tools hain jinki use zaroorat nahi
  (summariser jo email bhi bhej sakta hai).
- **Excessive permissions:** tool bahut bade rights ke saath chalta hai (database user jo
  `DROP` kar sakta hai, poori disk ka file reader).
- **Excessive autonomy:** asar wale actions bina human check ke chal jaate hain.

**Lethal trifecta**: jo agent (1) untrusted content padhta hai, (2) private data tak pahunch
sakta hai aur (3) bahar communicate kar sakta hai, use der saber us data ko bahar bhejne pe
majboor kar diya jaayega. Ek taang hata do.

```knowledge-check
{"questions": [{"id": "ais-ag-trifecta-q1", "type": "mcq", "prompt": "Ek agent public web pages padhta hai, user ke private notes padh sakta hai, aur HTTP requests bhej sakta hai. Kaunsa change 'lethal trifecta' todta hai?", "options": [{"id": "a", "text": "Har request log karo"}, {"id": "b", "text": "Kisi bhi external destination pe data bhejne ki uski ability hata do"}, {"id": "c", "text": "Bada model use karo"}, {"id": "d", "text": "Prompt mein 'exfiltrate mat karo' jodo"}], "correct": "b", "explanation": "External channel ke bina injected instructions private data kahin bhej hi nahi sakte."}]}
```

## Controls jo model ke bewakoof banne pe bhi tikte hain

1. **Least functionality:** har agent ko sirf wahi tools do jo uske kaam ke liye chahiye.
2. **Tools ke andar least privilege:** allowlists (recipients, paths, tables),
   read-only credentials, per-user scopes (*user ki tarah* kaam karo, admin ki tarah nahi).
3. Har tool call se pehle **code mein policy checks**, jaise
   `allow_tool_call(name, args)`.
4. Irreversible ya external actions (payments, bhejna, delete karna) ke liye
   **human approval**.
5. **Rate aur cost limits**, aur tool calls ke poore audit logs.

```knowledge-check
{"questions": [{"id": "ais-ag-control-q1", "type": "mcq", "prompt": "Agent ki recipient allowlist kahan enforce honi chahiye?", "options": [{"id": "a", "text": "System prompt mein"}, {"id": "b", "text": "RAG documents mein"}, {"id": "c", "text": "Model ki temperature setting mein"}, {"id": "d", "text": "send_email tool mein ya code ke policy check mein"}], "correct": "d", "explanation": "Code-level checks tikte hain, model ko chahe kuch bhi maangne ke liye manaaya jaaye."}]}
```
