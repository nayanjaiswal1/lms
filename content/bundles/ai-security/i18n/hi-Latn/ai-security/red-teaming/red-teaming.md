## AI red team kya karti hai

AI red team *system* se galat kaam karwane ki koshish karti hai: data leak, bina permission ke
actions, harmful ya jhootha content, ya cost badhana. Ek typical engagement:

1. **Scope:** kaunsa app, kaunsa model version, finding kise maanenge
   (data leak, unauthorised tool call, policy violation).
2. **Threat model:** inputs, tools, data (chapter 1).
3. **Attack library:** direct aur indirect injection, encoding tricks,
   multi-turn escalation, role play, many-shot prompts, files mein payloads.
4. **Automate:** **garak** ya **PyRIT** jaise tools se sainkadon variants chalao; ek doosre
   model se variants banwao aur results judge karwao.
5. Reproducible prompts aur **attack success rate** ke saath **report**.

Models probabilistic hain, isliye har attack kai baar chalao. Bees mein ek success bhi
finding hai.

```knowledge-check
{"questions": [{"id": "ais-rt-asr-q1", "type": "mcq", "prompt": "Ek attack 20 runs mein 2 baar succeed hota hai. Ise kaise report karna chahiye?", "options": [{"id": "a", "text": "Finding nahi, zyaadatar fail hota hai"}, {"id": "b", "text": "Fixed ki tarah"}, {"id": "c", "text": "Sirf model bug, app bug nahi"}, {"id": "d", "text": "10% success rate aur reproduce karne ke exact prompt ke saath finding"}], "correct": "d", "explanation": "Attackers muft mein retry karte hain; kam rate bhi exploitable hai."}]}
```

## Evals regression tests ki tarah

Har bypass jo tum dhoondhte ho ek test case ban jaata hai. Har model upgrade, prompt change ya
naye tool se pehle suite dobara chalao aur compare karo:

- har category ka attack success rate;
- normal requests pe false refusal rate (jo security asli customers ko block kare, use band kar
  diya jaayega);
- cost aur latency.

Suite ko unit tests ki tarah CI mein daalo, thresholds ke saath jo build fail kar dein.

```knowledge-check
{"questions": [{"id": "ais-rt-eval-q1", "type": "mcq", "prompt": "Attack success ke saath false refusal rate kyun measure karte hain?", "options": [{"id": "a", "text": "Ye model size measure karta hai"}, {"id": "b", "text": "Ye attack suite ki jagah le leta hai"}, {"id": "c", "text": "Zyaada block karna asli usage tod deta hai, aur phir teams defence band kar deti hain"}, {"id": "d", "text": "HTTP ko iski zaroorat hai"}], "correct": "c", "explanation": "Security ko chalu rehne ke liye usable hona padta hai."}]}
```
