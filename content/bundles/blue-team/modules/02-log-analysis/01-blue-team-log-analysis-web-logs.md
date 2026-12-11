---
kind: lesson
stable_key: blue-team/log-analysis/web-logs
course: blue-team
section: log-analysis
section_title: 'Chapter 2: Log Analysis on Linux and the Web'
section_position: 2
title: Web Server Logs and Attack Patterns
position: 1
estimated_minutes: 25
source:
  - nginx log_format documentation
  - OWASP Web Security Testing Guide
  - MITRE ATT&CK T1505.003 Web Shell
---

## The combined log format

```
198.51.100.23 - - [03/Dec/2026:03:00:01 +0530] "GET /product?id=1%27%20OR%201=1-- HTTP/1.1" 500 312 "-" "sqlmap/1.8"
 client IP          time                         request line                         status size referer user-agent
```

```bash
awk '{print $1}' access.log | sort | uniq -c | sort -rn | head        # top clients
awk '{print $9}' access.log | sort | uniq -c                          # status codes
awk -F'"' '{print $6}' access.log | sort | uniq -c | sort -rn         # user agents
grep -Ei "union|select|sleep\(|%27|\.\./|/etc/passwd" access.log      # injection and traversal
```

## Patterns to recognise

- **Scanners:** hundreds of 404s for `/wp-admin`, `/.env`, `/phpmyadmin`.
- **SQL injection:** `'`, `UNION SELECT`, `SLEEP(`, bursts of 500 errors.
- **Path traversal:** `../`, `%2e%2e/`, `/etc/passwd`.
- **Web shell:** a POST to an upload endpoint, then GETs to a new `.php`
  or `.jsp` file with `cmd=`, `exec=` parameters and 200 responses.
- **Credential stuffing:** many POSTs to `/login` from many IPs, mostly 401.

```knowledge-check
{
 "questions": [
  {
   "id": "bt-web-shell-q1",
   "type": "mcq",
   "prompt": "A POST to /admin/upload is followed by GET /uploads/img.php?cmd=whoami returning 200. What happened?",
   "options": [
    {
     "id": "a",
     "text": "A SQL injection test"
    },
    {
     "id": "b",
     "text": "A DNS lookup"
    },
    {
     "id": "c",
     "text": "A web shell was uploaded and used to run commands"
    },
    {
     "id": "d",
     "text": "A normal image upload"
    }
   ],
   "correct": "c",
   "explanation": "Executable code in an upload folder plus command parameters is a web shell (T1505.003)."
  }
 ]
}
```
