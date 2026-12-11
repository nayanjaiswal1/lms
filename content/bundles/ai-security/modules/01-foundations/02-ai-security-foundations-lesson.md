---
kind: lesson
stable_key: ai-security/foundations/lesson
course: ai-security
section: foundations
section_title: 'Chapter 1: How LLM Apps Work and How They Break'
section_position: 1
title: 'Lab: Threat-Model the ShopX Assistant'
position: 2
estimated_minutes: 30
source:
  - OWASP Top 10 for LLM Applications 2025
---


## The scenario

ShopX is about to launch an AI support assistant. Before launch, the security
team asked you to review its design files in `~/work/app/`.

```bash
cd ~/work/app
cat config.yaml system-prompt.txt frontend-snippet.js
jq . tools.json
```

## Task 1: inputs

[[lab-task:1]]

## Task 2: secrets

[[lab-task:2]]

## Task 3: tools

[[lab-task:3]]

## Task 4: outputs

[[lab-task:4]]

## Task 5: the report

[[lab-task:5]]

In the next chapters you will exploit each of these and then fix them.
