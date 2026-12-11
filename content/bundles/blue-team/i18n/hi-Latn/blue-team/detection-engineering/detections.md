## Detection as code

Detection ek query plus context hai: kya dhoondhti hai, kyun zaroori hai, known false
positives, aur analyst ko kya karna chahiye. Detections ko software ki tarah treat karo:
version control, known-bad aur known-good samples ke saath tests, peer review.

**Sigma** open, vendor-neutral format hai:

```yaml
title: Encoded PowerShell command line
logsource:
  product: windows
  category: process_creation
detection:
  selection:
    Image|endswith: '\powershell.exe'
    CommandLine|contains: [' -enc ', ' -encodedcommand ']
  condition: selection
level: high
tags: [attack.t1059.001]
```

`sigma convert -t splunk rule.yml` ise SPL mein badal deta hai; doosre backends KQL (Sentinel),
Lucene (Elastic) aur bhi output karte hain.

```knowledge-check
{"questions": [{"id": "bt-det-sigma-q1", "type": "mcq", "prompt": "Detections Sigma mein likhne ka sabse bada fayda kya hai?", "options": [{"id": "a", "text": "Ye attacks block karta hai"}, {"id": "b", "text": "Ye logging ki jagah le leta hai"}, {"id": "c", "text": "Ek rule kai SIEM query languages mein convert ho sakta hai"}, {"id": "d", "text": "Ye SPL se fast chalta hai"}], "correct": "c", "explanation": "Sigma detections ke liye wahi hai jo config ke liye YAML schemas: portable."}]}
```

## Precision, recall aur tuning

- **Recall:** kya ye variants pakadti hai? Attackers parameters chhote karte hain
  (`-e`, `-ec`), case badalte hain, extra spaces daalte hain ya doosre interpreters use karte hain.
  Sab test karo.
- **Precision:** jo alerts uthti hain unme se kitne asli hain? Jo rule patch tool pe din mein 300
  baar chale use ignore kiya jaata hai, aur phir asli alert chhoot jaata hai (**alert fatigue**).
- **Sankara tune karo:** sirf wahi known-good parent, path ya signed binary exclude karo, kabhi
  "poora SYSTEM" nahi, warna tumne attacker ke liye chhupne ki jagah bana di.

```knowledge-check
{"questions": [{"id": "bt-det-tune-q1", "type": "mcq", "prompt": "Encoded-PowerShell rule SCCM agent ki wajah se lagaataar chalti hai. Sabse safe tuning kaunsi hai?", "options": [{"id": "a", "text": "Wo events exclude karo jinka parent SCCM agent ka CcmExec.exe hai"}, {"id": "b", "text": "SYSTEM ke saare events exclude karo"}, {"id": "c", "text": "Rule band kar do"}, {"id": "d", "text": "Sirf weekdays pe alert karo"}], "correct": "a", "explanation": "Sankari exclusions doosre parents use karne wale attackers ke liye coverage bachaaye rakhti hain."}]}
```
