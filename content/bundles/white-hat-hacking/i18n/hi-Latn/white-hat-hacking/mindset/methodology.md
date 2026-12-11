## Penetration test ke phases

Professionals ek method follow karte hain taaki kuch chhoote nahi aur har step ka jawab diya ja
sake. Penetration Testing Execution Standard (PTES) ke phases:

1. **Pre-engagement:** scope, rules, authorisation (pichhla lesson).
2. **Reconnaissance / intelligence gathering:** pehle passive (OSINT, DNS, public code, job posts)
   phir active (scanning).
3. **Threat modelling:** kaunse assets zaroori hain, unpe kaun attack karega, kaise.
4. **Vulnerability analysis:** services aur versions ko known kamzoriyon se map karo; application
   logic test karo.
5. **Exploitation:** saabit karo ki vulnerability asli hai, dhyaan se.
6. **Post-exploitation:** yahan se attacker kahan tak pahunch sakta hai? Privilege escalation,
   lateral movement, data access - scope ke andar.
7. **Reporting:** wo asli product jo tum bechte ho (chapter 9).

Beginners step 5 ki taraf bhaagte hain. Experienced testers zyaadatar time 2 aur 4 mein lagaate
hain, kyunki achha recon hi bugs dhoondhta hai.

```knowledge-check
{"questions": [{"id": "whh-meth-phases-q1", "type": "mcq", "prompt": "Kaunsa phase wo deliverable banata hai jiske liye client asal mein paisa deta hai?", "options": [{"id": "a", "text": "Exploitation"}, {"id": "b", "text": "Reconnaissance"}, {"id": "c", "text": "Reporting"}, {"id": "d", "text": "Post-exploitation"}], "correct": "c", "explanation": "Saaf report ke bina pentest client ke kisi kaam ka nahi. Report hi product hai; baaki sab uska saboot banata hai."}]}
```

## Test ke prakaar

- **Black box:** tumhe sirf naam ya IP milta hai, bahar ke attacker ki tarah.
- **Grey box:** tumhe ek normal user account ya kuch documentation milta hai. Sabse common, kyunki
  limited time mein sabse zyaada value deta hai.
- **White box:** poora source code aur architecture access. Sabse zyaada dhoondhta hai.

Target ke hisaab se bhi: external network, internal network, web application, mobile, cloud
configuration, Active Directory, wireless, physical, social engineering. Aur goal ke hisaab se:
**pentest** zyaada se zyaada kamzoriyaan dhoondhta hai; **red team** exercise ek maqsad ke peeche
chupke se jaati hai taaki detection aur response test ho (blue team, is track ka Part 3).

```knowledge-check
{"questions": [{"id": "whh-meth-kinds-q1", "type": "mcq", "prompt": "Ek bank jaanna chahta hai ki SWIFT servers tak pahunchne ki koshish karte asli attacker ko uska SOC notice karega ya nahi. Unhe kya chahiye?", "options": [{"id": "a", "text": "Black box web app pentest"}, {"id": "b", "text": "Red team engagement"}, {"id": "c", "text": "Vulnerability scan"}, {"id": "d", "text": "Code review"}], "correct": "b", "explanation": "Goal-driven, chupke se chalne wale attacker ke khilaaf detection aur response test karna hi red teaming ka kaam hai."}]}
```

## Kill chain aur MITRE ATT&CK

Defenders attacks ko common models se describe karte hain; tumhe bhi reports mein wahi bhasha
bolni chahiye.

**Cyber Kill Chain**: reconnaissance, weaponisation, delivery, exploitation, installation, command
and control, actions on objectives.

**MITRE ATT&CK** aaj har jagah use hone wala detailed version hai: tactics (*kyun*: Initial Access,
Execution, Persistence, Privilege Escalation, Defense Evasion, Credential Access, Discovery,
Lateral Movement, Collection, Exfiltration, Impact) aur IDs wali sainkadon techniques, jaise
**T1190 Exploit Public-Facing Application** ya **T1110 Brute Force**. Findings pe ATT&CK IDs ka
tag lagaane se blue team tumhari report se detections bana sakti hai.

```knowledge-check
{"questions": [{"id": "whh-meth-attack-q1", "type": "mcq", "prompt": "MITRE ATT&CK mein 'Credential Access' aur 'Lateral Movement' kis cheez ke examples hain?", "options": [{"id": "a", "text": "Techniques"}, {"id": "b", "text": "Tactics - us step pe attacker ka maqsad"}, {"id": "c", "text": "CVE identifiers"}, {"id": "d", "text": "Malware families"}], "correct": "b", "explanation": "Tactics 'kyun' hain (maqsad); T1110 Brute Force jaisi techniques 'kaise' hain."}]}
```
