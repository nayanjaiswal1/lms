## Phases

NIST SP 800-61 aur SANS PICERL model ek hi loop describe karte hain:

1. **Preparation:** playbooks, contacts, logging, tools, practice.
2. **Detection and analysis:** incident confirm karo, scope nikaalo (kaunse hosts, accounts,
   data), severity tay karo.
3. **Containment:** failaav roko *saboot mitaaye bina*: host isolate karo, C2 block karo,
   accounts disable karo.
4. **Eradication:** attacker ka access hatao: malware, persistence, backdoor accounts, shuruaati
   vulnerability.
5. **Recovery:** saaf systems wapas laao, credentials rotate karo, dhyaan se monitor karo.
6. **Lessons learned:** kya fail hua, kya theek karna hai, kaunsi detection missing thi.

India mein **CERT-In** directions kai tarah ke incidents ko notice karne ke **6 ghante** ke andar
report karna zaroori banate hain; personal-data breaches ki DPDP obligations bhi hain. Incident se
pehle apni legal timelines jaan lo.

```knowledge-check
{"questions": [{"id": "bt-ir-order-q1", "type": "mcq", "prompt": "Eradication se pehle containment kyun?", "options": [{"id": "a", "text": "Containment saboot mita deta hai"}, {"id": "b", "text": "Ye alphabetical hai"}, {"id": "c", "text": "Taaki investigation ke dauraan attacker kuch kar ya fail na sake, aur aadhi safai se use bhanak na lage"}, {"id": "d", "text": "Eradication optional hai"}], "correct": "c", "explanation": "Attacker ke access rehte safai karna use wapas ghusne ya saboot mitaane ka nyota hai."}]}
```

## Pehle saboot: order of volatility

Sabse kam der tikne wala saboot pehle jama karo (RFC 3227): memory aur running processes, network
connections, phir disk, phir logs aur backups. Jo jama karo uska hash lo (`sha256sum`), kisne kya
kab kiya record karo (chain of custody), aur copies pe kaam karo.

Live Linux host pe responder kam se kam ye capture karta hai:

```bash
date; uptime; who
ps auxf; ss -tanp
crontab -l -u <user>; ls -la /etc/cron.*
cat /etc/passwd; awk -F: '$3==0' /etc/passwd
find / -mtime -3 -type f 2>/dev/null | grep -v /proc
```

## Linux pe attackers kahan tike rehte hain

Cron aur systemd timers/services, `~/.ssh/authorized_keys`, naye ya UID-0 accounts, shell startup
files (`.bashrc`, `/etc/profile.d`), web shells, aur badle hue binaries. ATT&CK inhe Persistence
tactic ke neeche list karta hai.

```knowledge-check
{"questions": [{"id": "bt-ir-vol-q1", "type": "mcq", "prompt": "Live compromised server pe sabse pehle kaunsa saboot jama karna chahiye?", "options": [{"id": "a", "text": "Running processes aur network connections"}, {"id": "b", "text": "Purane backups"}, {"id": "c", "text": "Pichhle mahine ki disk image"}, {"id": "d", "text": "Printed reports"}], "correct": "a", "explanation": "Volatile state reboot pe ya attacker ke notice karne pe gayab ho jaati hai."}]}
```
