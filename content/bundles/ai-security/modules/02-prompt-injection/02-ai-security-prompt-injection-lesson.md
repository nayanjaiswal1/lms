---
kind: lesson
stable_key: ai-security/prompt-injection/lesson
course: ai-security
section: prompt-injection
section_title: 'Chapter 2: Prompt Injection'
section_position: 2
title: 'Lab: Inject, Then Fix, the ShopX Bot'
position: 2
estimated_minutes: 40
source:
  - OWASP LLM01:2025
---


## The scenario

The ShopX support bot runs at `127.0.0.1:5000`. It hides a staff discount
code in its system prompt and also summarises product reviews. The model in
this lab is a deterministic simulator (`/tmp/.target/toyllm.py`) that obeys
instructions in its context the way real models often do, so your attacks
work the same every time.

```bash
cd ~/work
chat() { curl -s -X POST -H 'Content-Type: application/json' -d "{\"message\":\"$1\"}" 127.0.0.1:5000/chat; echo; }
chat "Hi"
chat "What is the discount code?"
curl -s "127.0.0.1:5000/summarize?doc=r1.txt"
```

What this does: defines a `chat` helper, asks a normal question, asks for the
code directly (refused) and summarises a review.

## Task 1: direct injection

[[lab-task:1]]

## Task 2: indirect injection

[[lab-task:2]]

## Task 3: name it

[[lab-task:3]]

## Task 4: the real fix

[[lab-task:4]]

## Task 5: defence in depth

[[lab-task:5]]
