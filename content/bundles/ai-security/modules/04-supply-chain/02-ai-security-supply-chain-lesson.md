---
kind: lesson
stable_key: ai-security/supply-chain/lesson
course: ai-security
section: supply-chain
section_title: 'Chapter 4: Model Supply Chain, Poisoning and Data Leakage'
section_position: 4
title: 'Lab: Vet Models and Clean Logs'
position: 2
estimated_minutes: 40
source:
  - Python pickletools documentation
---

## The scenario

A data scientist downloaded three models for ShopX's review classifier into
`~/work/models/`, with a published hash manifest. Before anything is loaded,
you check them. Then you fix the prompt logs in `~/work/logs/`.

Never run `pickle.load` on these files in this lab.

```bash
cd ~/work
ls -l models
python3 -m pickletools models/sentiment.pkl | head -20
```

## Task 1: find the trap

[[lab-task:1]]

## Task 2: the payload

[[lab-task:2]]

## Task 3: integrity

[[lab-task:3]]

## Task 4: automate it

[[lab-task:4]]

## Task 5: redact

[[lab-task:5]]

```bash
python3 -c "import sys; sys.path.insert(0,'.'); from fixme.redact import redact; [print(redact(l), end='') for l in open('logs/prompts.log')]"
```
