## Stateful packet filters

Firewall rules ko **upar se neeche check karta hai; pehla match jeetta hai**, phir chain ki
**default policy** lagti hai. Stateful firewalls connections track karte hain, to ek rule
`ESTABLISHED,RELATED -j ACCEPT` har reply ko andar aane deta hai, aur tumhe sirf *naye*
connections ke rules likhne padte hain.

```
*filter
:INPUT DROP                                         # default deny
-A INPUT -i lo -j ACCEPT
-A INPUT -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT
-A INPUT -p tcp --dport 443 -j ACCEPT               # public web
-A INPUT -p tcp --dport 22 -s 10.0.0.0/24 -j ACCEPT # SSH sirf admin net se
```

Yahi idea cloud **security groups**, Kubernetes **NetworkPolicies**, aur modern Linux pe
nftables mein dikhta hai.

```knowledge-check
{"questions": [{"id": "nho-fw-order-q1", "type": "mcq", "prompt": "Rules: 1) -p tcp --dport 22 -j DROP  2) -p tcp --dport 22 -s 10.0.0.5 -j ACCEPT. Kya 10.0.0.5 SSH kar sakta hai?", "options": [{"id": "a", "text": "Haan - zyaada specific rule jeetta hai"}, {"id": "b", "text": "Haan - ACCEPT hamesha DROP ko harata hai"}, {"id": "c", "text": "Sirf IPv6 pe"}, {"id": "d", "text": "Nahi - rule 1 pehle match hota hai aur drop kar deta hai"}], "correct": "d", "explanation": "Firewall rules first match hain, most specific nahi. Exceptions ko general rule se pehle rakho."}]}
```

## Ruleset audit karna

Kya dhoondhna hai:

1. Inbound chains pe **default policy ACCEPT**.
2. Management aur data ports (22, 3389, 3306, 5432, 6379, 9200, 27017)
   **bina source restriction** ke khule.
3. Aise rules jinhe pehle wala bada rule chhupa deta hai (dead ya gumraah karne wale rules).
4. Incident ke dauraan "temporarily" jode gaye `any any` rules.
5. Egress filtering nahi: compromised server poore internet tak pahunch sakta hai
   (reverse shells, exfiltration).

**Segmentation:** web, app, database aur admin networks ko alag zones mein rakho aur sirf
zaroori flows allow karo (web -> app -> db). Tab compromised web server poori company scan
nahi kar sakta. Yahi **zero trust** ka core hai: kisi connection pe sirf isliye trust mat karo
ki wo "andar" hai.

```knowledge-check
{"questions": [{"id": "nho-fw-audit-q1", "type": "mcq", "prompt": "Server firewall audit mein kaunsa rule sabse buri finding hai?", "options": [{"id": "a", "text": "-A INPUT -p tcp --dport 6379 -j ACCEPT (Redis, koi source restriction nahi)"}, {"id": "b", "text": "-A INPUT -i lo -j ACCEPT"}, {"id": "c", "text": "Public web server pe -A INPUT -p tcp --dport 443 -j ACCEPT"}, {"id": "d", "text": "-A INPUT -m conntrack --ctstate ESTABLISHED -j ACCEPT"}], "correct": "a", "explanation": "Duniya ke liye khule bina authentication wale data stores ka roz mass-exploitation hota hai."}]}
```
