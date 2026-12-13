---
kind: lesson
stable_key: 100-days/day-50/lesson
course: 100-days-of-devops
section: day-50-secrets-variables
section_title: 'Day 50: Secrets and variables in CI'
section_position: 59
section_group: 'Block 5: CI/CD (days 46 to 55)'
title: 'Day 50: Keep credentials out of the repository and out of the logs'
estimated_minutes: 50
source:
  - original
---

A pipeline needs credentials: a token to publish a package, a key to deploy, a password for a test database. Handling them wrongly is one of the most common ways teams leak access. Today you use the two stores a CI server gives you, **secrets** (confidential) and **variables** (plain configuration), and you learn where secrets leak anyway. The repository is `secrets-lab`; the API examples are in `README.txt`.

## Secrets: write-only, scoped, masked

A secret is created in the repository (or organisation) settings, or through the API, and is read in a workflow as `${{ secrets.NAME }}`. Three properties matter: it cannot be read back (only replaced), it exists in the job only when the workflow references it, and the runner replaces its exact value in logs with `***`.

```yaml
- name: call the api
  env:
    API_TOKEN: ${{ secrets.API_TOKEN }}
  run: ./call-api.sh
```

Set it in the `env:` of the single step that needs it, not for the whole workflow. Never write the value into a file, a commit, an image or a command-line argument (arguments show up in process lists and error messages). A secret that was ever committed must be treated as leaked even after deleting the file: rotate it.

[[lab-task:1]]

## Variables: configuration you can read

Variables use `${{ vars.NAME }}` and are intended for non-sensitive settings: regions, endpoints, feature switches, names of registries. They show up unmasked in the settings and in logs, which is what you want for something you have to debug. A useful rule: if leaking it would hurt, it is a secret; otherwise it is a variable, and it stays out of the code so one workflow can run with different settings per repository or environment.

[[lab-task:2]]

## Where secrets leak anyway

Masking is a string comparison, nothing smarter. These leak although the secret is "protected": a base64 or hex or URL-encoded copy, a substring, a value split over several lines, `set -x` (shell tracing prints the expanded command), an error message that echoes a request header, and a debug step that dumps the environment (`env`, `printenv`). Defences: do not print derived values, turn off tracing around secret use, register derived values with the workflow command `::add-mask::VALUE`, and prefer short-lived credentials issued per run over long-lived ones. Also remember that a workflow can be changed by anyone who can push a branch, so secrets must not be exposed to code from untrusted forks (day 52).

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d50-q1", "type": "mcq",
    "prompt": "A job prints the output of 'echo $TOKEN | base64'. The log shows the full base64 text although TOKEN is a secret. Why was it not masked?",
    "options": [
      {"id": "a", "text": "Masking compares output with the exact secret value; an encoded copy is a different string"},
      {"id": "b", "text": "Base64 output is never logged"},
      {"id": "c", "text": "Secrets are only masked on weekdays"},
      {"id": "d", "text": "The runner masks only values shorter than 8 characters"}
    ],
    "correct": "a",
    "explanation": "The runner has no idea that the text is derived from a secret. Do not print derived values, or register them with ::add-mask::." },
  { "id": "d50-q2", "type": "mcq",
    "prompt": "Which of these belongs in a variable rather than a secret?",
    "options": [
      {"id": "a", "text": "The name of the cloud region the app is deployed to"},
      {"id": "b", "text": "A database password"},
      {"id": "c", "text": "A private signing key"},
      {"id": "d", "text": "An API token for the registry"}
    ],
    "correct": "a",
    "explanation": "A region is configuration: harmless to show, and easier to debug when visible. The others would give access if leaked." }
] }
```
