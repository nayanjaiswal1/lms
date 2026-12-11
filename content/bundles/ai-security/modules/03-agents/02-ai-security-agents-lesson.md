---
kind: lesson
stable_key: ai-security/agents/lesson
course: ai-security
section: agents
section_title: 'Chapter 3: Agents, Tools and Excessive Agency'
section_position: 3
title: 'Lab: Stop an Inbox Agent Exfiltrating Data'
position: 2
estimated_minutes: 40
source:
  - OWASP LLM05 and LLM06:2025
---

## The scenario

ShopX gave an AI agent access to the shared inbox, a file reader and an email
sender. Three emails are waiting in `~/work/inbox/`. The agent runs at
`127.0.0.1:5001`; the model is the same deterministic simulator as before,
and it calls whatever `CALL tool(args)` it reads.

```bash
cd ~/work
cat inbox/*.txt
curl -s -X POST 127.0.0.1:5001/agent/run | jq .
cat outbox.log
```

## Task 1: the destination

[[lab-task:1]]

## Task 2: the data

[[lab-task:2]]

## Task 3: recipient allowlist

[[lab-task:3]]

## Task 4: file scope

[[lab-task:4]]

## Task 5: output escaping

[[lab-task:5]]

Run the agent once more after your fixes: the invoice confirmation still
goes out, and the audit email's calls show `"allowed": false`.
