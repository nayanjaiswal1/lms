## Model bas ek dabba hai

LLM text (tokens) leta hai aur aage ka text predict karta hai. Akele wo na browse kar sakta hai,
na yaad rakh sakta hai, na kuch kar sakta hai. Products use lapet dete hain:

```
user ──► app server ──► prompt = system prompt + retrieved docs + history + user message
                              │
                              ▼
                            LLM ──► text, ya tool call karne ki request
                              │
                 tools: search, read_file, send_email, SQL, payments ...
```

- **System prompt:** developer ke instructions ("Tum ShopX support ho...").
- **RAG (retrieval-augmented generation):** app document store mein search karta hai aur
  sabse relevant chunks prompt mein chipka deta hai.
- **Tools / function calling:** model ek structured request nikaalta hai
  (`send_email(to, body)`); use *app* chalata hai aur result wapas deta hai.
- **Agent:** model, tool, model, tool ka loop, jab tak kaam poora na ho.

```knowledge-check
{"questions": [{"id": "ais-app-rag-q1", "type": "mcq", "prompt": "RAG chatbot mein company ke documents ka text kahan pahunchta hai?", "options": [{"id": "a", "text": "Ek alag encrypted channel mein jispe model kuch nahi kar sakta"}, {"id": "b", "text": "Sirf database mein"}, {"id": "c", "text": "Prompt mein, instructions aur user ke message ke saath chipka hua"}, {"id": "d", "text": "Model ke weights mein, har raat retrain hoke"}], "correct": "c", "explanation": "Retrieved text usi prompt ka hissa ban jaata hai - isiliye wo instructions le ja sakta hai."}]}
```

## Asli problem: code aur data ka ek hi channel

SQL mein humne code ko data se alag karna seekha (parameterised queries). LLM mein aisa koi
batwara nahi hai: system prompt, customer review aur email, sab bas tokens hain. Model jo bhi
padhta hai use instruction maan sakta hai. Yahi ek baat prompt injection, indirect injection aur
zyaadatar agent attacks samjha deti hai. Model **non-deterministic aur manaaya ja sakne wala**
bhi hai, to "prompt bolta hai X kabhi mat karo" ek request hai, control nahi.

Security ka thumb rule: **model ko apne app ke andar baithe ek untrusted user ki tarah treat karo**.
Jahan tak wo pahunch sakta hai, ek chaalaak input use wahan pahuncha sakta hai.

```knowledge-check
{"questions": [{"id": "ais-app-channel-q1", "type": "mcq", "prompt": "'System prompt bolta hai secret kabhi mat batao' security control kyun nahi hai?", "options": [{"id": "a", "text": "Models system prompt padh nahi sakte"}, {"id": "b", "text": "Capital letters mein likho to control hai"}, {"id": "c", "text": "Context ka doosra text model ko use ignore karne ke liye mana sakta hai"}, {"id": "d", "text": "System prompts public hote hain"}], "correct": "c", "explanation": "Instructions probabilistic guidance hain; rules model ke bahar code mein enforce karo."}]}
```
