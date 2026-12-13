---
kind: lesson
stable_key: 100-days/day-86/lesson
course: 100-days-of-devops
section: day-86-image-scanning
section_title: 'Day 86: Scanning for vulnerabilities'
section_position: 103
section_group: 'Block 9: DevSecOps (days 86 to 92)'
title: 'Day 86: Scan a project with trivy and fix what it finds'
estimated_minutes: 45
source:
  - original
---

You cannot defend what you cannot see. A scanner turns "are we vulnerable?" into a list: which package, which version, which CVE, how severe, and which version fixes it. Today you use trivy, an open-source scanner, against a small project. The vulnerability database is baked into the lab, so scans run offline; add `--skip-db-update` when you run it by hand (the lab sets offline defaults, but being explicit shows what a CI job must do on a network without internet access).

## Scanning a project

`trivy fs DIR` walks a directory, finds dependency manifests and lock files (`requirements.txt`, `package-lock.json`, `go.mod` and many more), and reports vulnerabilities. Each finding has a CVE id, the installed version, the fixed version and a severity from LOW to CRITICAL. The scanner reports what is installed, not whether your code reaches the vulnerable function, so the severity is a starting point for judgement.

```bash
trivy fs --severity HIGH,CRITICAL --ignore-unfixed --skip-db-update app
trivy fs --format json -o scan.json app
jq -r '.Results[].Vulnerabilities[] | [.PkgName, .InstalledVersion, .FixedVersion, .VulnerabilityID] | @tsv' scan.json
```

`--ignore-unfixed` hides findings nobody can fix yet. `--exit-code 1` makes the command fail when something is found, which is how a pipeline gate works.

[[lab-task:1]]

## Fixing: upgrade, do not hide

The list tells you what to change. Usually the fix is a newer version of the same package: pin it exactly (`name==1.2.3`), run the tests, rescan. Sometimes the fix is a major upgrade with breaking changes; sometimes the vulnerable package is only pulled in indirectly and you must upgrade its parent. When no fix exists you decide to accept, mitigate or replace the package, and you write the decision down with an expiry (day 88). What you do not do is delete the manifest line or add the finding to an ignore file to turn the build green.

[[lab-task:2]]

## Scanning configuration too

Vulnerabilities in code are one risk. Misconfiguration is the other: a container running as root, an unpinned base image, a public bucket. `trivy config DIR` checks Dockerfiles, Kubernetes manifests, Terraform and more against a rule set. Rules have ids (for Dockerfiles `DS-0001` ... ), a severity and a link that explains the fix.

```bash
trivy config --skip-check-update app
```

Fix the cause in the file rather than suppressing the rule. Some rules are easy to satisfy, and a few (like a health check) are matters of policy: your organisation decides which it enforces, which is exactly what policy as code (day 89) is for.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d86-q1", "type": "mcq",
    "prompt": "A scan of your project was clean last month and is not clean today, although nobody changed the code. What is the most likely reason?",
    "options": [
      {"id": "a", "text": "The vulnerability database now knows about vulnerabilities in packages you already use"},
      {"id": "b", "text": "The scanner has a bug that only appears on Mondays"},
      {"id": "c", "text": "Your code compiled differently"},
      {"id": "d", "text": "Severity ratings are random"}
    ],
    "correct": "a",
    "explanation": "Vulnerabilities are disclosed continuously. The same dependencies are checked against new data, so scans must repeat on a schedule, not only when the code changes." },
  { "id": "d86-q2", "type": "mcq",
    "prompt": "The pipeline fails because of a CRITICAL finding in a package for which no fixed version exists. What is the responsible response?",
    "options": [
      {"id": "a", "text": "Assess the exposure, mitigate or replace the package, and if you accept the risk record it with an owner and an expiry date"},
      {"id": "b", "text": "Delete the lock file so the scanner finds nothing"},
      {"id": "c", "text": "Lower the severity of the finding in the report"},
      {"id": "d", "text": "Turn the scan step off"}
    ],
    "correct": "a",
    "explanation": "An unfixable finding is a risk decision. Making it explicit and temporary keeps it visible; hiding it does not remove it." }
] }
```
