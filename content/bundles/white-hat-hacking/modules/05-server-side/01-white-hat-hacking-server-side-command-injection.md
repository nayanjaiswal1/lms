---
kind: lesson
stable_key: white-hat-hacking/server-side/command-injection
course: white-hat-hacking
section: server-side
section_title: 'Chapter 5: Server-Side Attacks'
section_position: 5
title: OS Command Injection
position: 1
estimated_minutes: 15
source:
  - OWASP OS Command Injection Defense Cheat Sheet
  - CWE-78
  - PortSwigger - OS command injection
---

## How it happens

Apps that "just call a command" with user input pass it to a shell:

```text
os.system("ping -c 1 " + host)
subprocess.run(f"convert {filename} out.png", shell=True)
exec(`nslookup ${domain}`)            // Node child_process.exec
```

The shell interprets metacharacters, so the input becomes extra commands:

| Payload | Effect |
|---------|--------|
| `127.0.0.1; id` | runs `id` after ping |
| `127.0.0.1 && id` | runs `id` if ping succeeds |
| `127.0.0.1 \| id` | pipes into `id` |
| `$(id)` or `` `id` `` | command substitution |
| newline (`%0a`) | starts a new command |

When output isn't shown (blind injection), testers confirm with a delay
(`; sleep 5`) or an outbound request to a server they control.

```knowledge-check
{ "questions": [
  { "id": "whh-cmdi-meta-q1", "type": "mcq",
    "prompt": "An app runs subprocess.run('nslookup ' + d, shell=True). Which input proves injection without seeing output?",
    "options": [{"id":"a","text":"example.com"},{"id":"b","text":"example.com; sleep 5"},{"id":"c","text":"' OR 1=1--"},{"id":"d","text":"<script>alert(1)</script>"}],
    "correct": "b",
    "explanation": "A response that takes 5 seconds longer proves the shell ran your command. The others are other bug classes." }
] }
```

## Fixing it

1. **Don't shell out** when a library exists (use a DNS library rather than
   `nslookup`, an image library rather than `convert`).
2. **Pass an argument list without a shell:**
   `subprocess.run(["ping", "-c", "1", host])`, `execFile` in Node,
   `exec.Command("ping", "-c", "1", host)` in Go. No shell means `;` and
   `$( )` are just characters.
3. **Validate** the value against what it should be (an IP address, a
   hostname pattern) and reject values starting with `-`, which could become
   an option (argument injection, e.g. `--output=/etc/...`).
4. Run the service as a low-privilege user in a container with no secrets
   lying around.

```knowledge-check
{ "questions": [
  { "id": "whh-cmdi-fix-q1", "type": "mcq",
    "prompt": "After switching to subprocess.run(['tar', 'czf', 'out.tgz', name]), what can a malicious name still do?",
    "options": [{"id":"a","text":"Nothing at all"},{"id":"b","text":"Inject options like --checkpoint-action=... because tar parses arguments starting with -"},{"id":"c","text":"Run ; commands"},{"id":"d","text":"SQL injection"}],
    "correct": "b",
    "explanation": "No shell stops metacharacters, but the program itself still parses options. Reject leading '-' or put '--' before user values." }
] }
```
