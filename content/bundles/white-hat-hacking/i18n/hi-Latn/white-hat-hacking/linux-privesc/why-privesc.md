## Foothold se poore control tak

Zyaadatar asli compromises ek low-privilege foothold se shuru hote hain: `www-data` ki tarah chalta
web app, phish hue developer ki SSH key, ek vulnerable service account. Ye poora breach banega ya
nahi, ye is pe depend karta hai ki us user se **root** tak jaana kitna aasaan hai. Wo step
*privilege escalation* hai (MITRE ATT&CK tactic TA0004).

Pentest report mein privilege-escalation path "attacker web app ki files padh sakta tha" ko
"attacker server aur jahan tak wo pahunchta hai sab pe kabza kar sakta tha" mein badal deta hai.
Isiliye auditors ise check karte hain, aur defenders iske khilaaf hardening karte hain.

```knowledge-check
{"questions": [{"id": "whh-pe-why-q1", "type": "mcq", "prompt": "Pentest reports local privilege-escalation path ko serious kyun maanti hain, jab use pehle se foothold chahiye?", "options": [{"id": "a", "text": "Attacker andar aa gaya to koi farak nahi padta"}, {"id": "b", "text": "Ye limited compromise (ek service account) ko host aur jahan tak wo pahunchta hai uske poore control mein badal deta hai"}, {"id": "c", "text": "Ye sirf Windows pe asar karta hai"}, {"id": "d", "text": "Kyunki ye hamesha remotely exploitable hai"}], "correct": "b", "explanation": "Footholds common hain. Escalation paths tay karte hain ki wo kitne bure banenge, to unhe hatana nuksaan ka daayra simit karta hai."}]}
```

## Misconfiguration classes jo auditors check karte hain

| Class | Kya galat hota hai | Hardening |
|-------|-----------------|-----------|
| Root jo chalata hai wo writable | cron scripts, systemd units, root ke `PATH` ke scripts jo doosre likh sakte hain | root-owned, mode 755 ya usse strict |
| Bahut chauda sudo | general-purpose tools pe sudo (editors, pagers, interpreters, `find`, `tar`) | sudo sirf sankare, khaas kaam ke scripts ke liye |
| Anjaan SUID/SGID aur capabilities | SUID root wale interpreters ya custom binaries, `cap_setuid` | baseline banao aur jo zaroori nahi wo hatao |
| Exposed secrets | shell history, config files, environment, backups mein passwords | secrets manager, file permissions, rotation |
| Kamzor file permissions | padhne laayak `/etc/shadow` backups, writable `/etc/passwd` | package defaults, file-integrity monitoring |
| Unpatched kernel aur services | known local root bugs (jaise Dirty Pipe, CVE-2022-0847) | patching, livepatch |
| Container breakouts | Docker group membership, privileged containers, mounted docker socket | rootless containers, socket mounts nahi |

**GTFOBins** standard Unix programs ka public catalogue hai jinka sudo ya SUID milne pe galat
istemaal ho sakta hai. Defenders ise sudoers files review karne ke liye use karte hain: agar sudo
rule ka koi program wahan listed hai, to wo rule asal mein "poora root" hai.

```knowledge-check
{"questions": [{"id": "whh-pe-classes-q1", "type": "mcq", "prompt": "Production host pe ek developer 'docker' group mein hai. Auditors ise flag kyun karte hain?", "options": [{"id": "a", "text": "Docker group membership asal mein root hai, kyunki user host filesystem mount karne wala container shuru kar sakta hai"}, {"id": "b", "text": "Isse host slow hota hai"}, {"id": "c", "text": "Ye sirf Windows pe problem hai"}, {"id": "d", "text": "Ye koi issue nahi"}], "correct": "a", "explanation": "Docker daemon socket ka access host pe root ke barabar hai. Uski jagah rootless Docker ya kade control wala deploy tooling use karo."}]}
```
