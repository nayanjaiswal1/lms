## Chaar nateeje

| Verdict | Matlab | Example |
|---------|---------|---------|
| **True positive** | asli malicious activity | password spray jo kaamyaab hua |
| **Benign true positive** | detection sahi chali, par activity approved hai | vulnerability scanner ka scan |
| **False positive** | detection galat cheez pe chal gayi | company VPN ki wajah se "impossible travel" |
| **False negative** | attack hua par alert nahi | sirf hunting se mila |

## Triage routine (har alert pe 5-10 minute)

1. **Alert padho:** kaunsa rule, kaunsa host aur user, kab?
2. **Context jodo:** asset inventory (ye host kya hai? tier 0?), user ka role,
   change tickets, IP pe threat intel.
3. **Aas-paas dekho:** ek time window mein usi user, host ya IP ke doosre alerts.
   Akele alerts aksar noise hote hain; **chains** incidents hoti hain.
4. **Faisla karo aur likho:** verdict, severity, ATT&CK mapping, agle steps.
5. Identity infrastructure (domain controllers, IdP) ko chhoone wali ya execution ya lateral
   movement ke saboot wali har cheez **escalate** karo.

```knowledge-check
{"questions": [{"id": "bt-tri-chain-q1", "type": "mcq", "prompt": "Ek failed-login alert aur ek successful VPN login alert ka source IP same hai, 30 minute ke farak pe. Kya karoge?", "options": [{"id": "a", "text": "Dono ko noise maan ke close karo"}, {"id": "b", "text": "Sirf failed-login alert close karo"}, {"id": "c", "text": "Teesre alert ka intezaar karo"}, {"id": "d", "text": "Dono ko ek incident maano: shayad password guessing kaamyaab ho gayi"}], "correct": "d", "explanation": "IP, user aur time se correlation kamzor signals ko incident bana deta hai."}]}
```
