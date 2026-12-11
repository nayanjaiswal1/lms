## Security operations centre

SOC din-raat organisation ke systems pe nazar rakhta hai aur threats ka jawab deta hai.
Kaam tiers mein bata hota hai:

- **Tier 1 / L1 analyst:** alerts triage karta hai: true ya false positive, kaafi context hai ya
  nahi, escalate ya close. Zyaadatar entry-level jobs yahin hain.
- **Tier 2 / incident responder:** confirmed incidents ki investigation, unka scope aur
  containment karta hai.
- **Tier 3 / threat hunter, detection engineer:** jo alerts se chhoot jaata hai use dhoondhta hai
  aur nayi detections likhta hai.

Tools: **SIEM** (Splunk, Microsoft Sentinel, Elastic, Wazuh) logs jama karta hai aur alerts
uthata hai; **EDR** (Defender, CrowdStrike) endpoints pe nazar rakhta hai;
**SOAR** response steps automate karta hai.

```knowledge-check
{"questions": [{"id": "bt-soc-tier-q1", "type": "mcq", "prompt": "Aam taur pe sabse pehle kaun decide karta hai ki alert true positive hai ya false?", "options": [{"id": "a", "text": "Attacker"}, {"id": "b", "text": "Firewall vendor"}, {"id": "c", "text": "Tier 1 SOC analyst"}, {"id": "d", "text": "CEO"}], "correct": "c", "explanation": "Triage L1 ka core kaam hai."}]}
```

## Frameworks jo analysts roz use karte hain

- **CIA triad:** confidentiality, integrity, availability: ye alert inme se kisko khatra deta hai?
- **Cyber kill chain:** recon, weaponise, deliver, exploit, install, command and control,
  actions on objectives. Jitna jaldi todo, utna sasta.
- **MITRE ATT&CK:** asli attackers ke **tactics** (kyun: initial access, execution,
  persistence, privilege escalation, credential access, lateral movement, exfiltration...) aur
  **techniques** (kaise: T1110 Brute Force, T1059.001 PowerShell) ka matrix. Alerts, detections
  aur reports technique IDs refer karte hain.

```knowledge-check
{"questions": [{"id": "bt-soc-attack-q1", "type": "mcq", "prompt": "ATT&CK mein 'Credential Access' kya hai?", "options": [{"id": "a", "text": "Ek SIEM product"}, {"id": "b", "text": "Ek tactic - us stage pe attacker ka maqsad"}, {"id": "c", "text": "Ek technique ID"}, {"id": "d", "text": "Ek malware family"}], "correct": "b", "explanation": "Tactics 'kyun' hain; T1110 jaisi techniques 'kaise' hain."}]}
```
