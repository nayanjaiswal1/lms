## Guardrails ki layers

```
input ─► [rate limit, size limit] ─► [injection / abuse classifier] ─► model
model ─► [output checks: secrets, PII, policy, schema] ─► [tool policy] ─► user / tools
```

- **Input:** size aur token limits, per-user rate limits (LLM10), injection aur abuse
  classifiers.
- **Output:** secret aur PII filters, schema validation, content policy.
- **Tools:** allowlists aur approvals (chapter 3).

## Kya log karna hai aur kis pe alert

- har user ke detector hits (pachaas injection attempts wala ek user attacker hai,
  confused customer nahi);
- policy ne jo tool calls deny kiye;
- output-filter redactions (redaction ka matlab leak hote hote bacha);
- har user aur har ghante ka token kharch (bhaagte agents, denial of wallet).

Metadata aur redacted text log karo, raw personal data nahi (chapter 4).

```knowledge-check
{"questions": [{"id": "ais-mon-alert-q1", "type": "mcq", "prompt": "Kaunsa signal tumhare LLM app pe active attacker ka sabse achha ishaara hai?", "options": [{"id": "a", "text": "Ek lamba par normal sawaal"}, {"id": "b", "text": "Ek account baar baar injection detector aur output redactions trigger kar raha hai"}, {"id": "c", "text": "Normal order-status sawaalon mein spike"}, {"id": "d", "text": "Model update ke dauraan latency"}], "correct": "b", "explanation": "Ek source se baar baar policy hits jaan-boojh ke probing dikhate hain."}]}
```
