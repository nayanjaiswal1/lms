---
kind: lesson
stable_key: white-hat-hacking/server-side/traversal-and-uploads
course: white-hat-hacking
section: server-side
section_title: 'Chapter 5: Server-Side Attacks'
section_position: 5
title: Path Traversal and File Uploads
estimated_minutes: 20
source:
  - OWASP WSTG-ATHZ-01 Directory Traversal
  - OWASP File Upload Cheat Sheet
  - CWE-22
  - CWE-434
---

## Path traversal

When an app builds a file path from user input, `../` walks out of the
intended folder:

```
/download?file=invoice.pdf          -> /srv/app/public/invoice.pdf
/download?file=../config/.env       -> /srv/app/config/.env
/download?file=../../../../etc/passwd
```

Variations that bypass naive filters: URL encoding (`%2e%2e%2f`), double
encoding (`%252e%252e%252f`), backslashes on Windows (`..\..\`), absolute
paths (`/etc/passwd`; in Python `os.path.join(base, "/etc/passwd")` throws
the base away), and `....//` when a filter strips `../` once.

High-value files to prove impact: the app's own config and `.env`, source
code, `/proc/self/environ` (environment variables), cloud credential files.

```knowledge-check
{ "questions": [
  { "id": "whh-trav-basic-q1", "type": "mcq",
    "prompt": "A filter removes every '../' from the file parameter once. Which input still escapes the folder?",
    "options": [{"id":"a","text":"..%00/"},{"id":"b","text":"....//....//etc/passwd"},{"id":"c","text":"./etc/passwd"},{"id":"d","text":"etc/passwd"}],
    "correct": "b",
    "explanation": "Removing '../' from '....//' leaves '../'. Single-pass stripping filters are classic bypasses." }
] }
```

**Fix:** don't take paths from users at all when you can (map an id to a
file). Otherwise resolve the final path (`realpath`) and check it is still
inside the base directory, and serve with a low-privilege user.

## Unrestricted file upload

Upload features go wrong in three ways:

1. **Executable upload:** a `.php`, `.jsp` or `.aspx` saved inside the web
   root gets executed by the server, giving remote code execution.
2. **Stored XSS:** an `.html` or `.svg` served from the main domain runs
   script in that origin.
3. **Path tricks:** a file name like `../../app/config.py` overwrites code.

Weak checks attackers bypass: trusting the `Content-Type` header (client
controlled), checking only the extension's end (`shell.php.jpg`,
`shell.pHp`), magic-byte checks alone (a valid GIF header followed by code).

**Fix:** store uploads outside the web root or in object storage, generate
your own random file names, allowlist extensions *and* validate content,
serve with `Content-Disposition: attachment` from a separate domain, and set
size limits.

```knowledge-check
{ "questions": [
  { "id": "whh-upload-fix-q1", "type": "mcq",
    "prompt": "Which single change most reduces the risk of uploaded files being executed?",
    "options": [{"id":"a","text":"Check the Content-Type header"},{"id":"b","text":"Store uploads outside the web root (or in object storage) under random names, served as downloads"},{"id":"c","text":"Block files named shell.php"},{"id":"d","text":"Limit uploads to 10 MB"}],
    "correct": "b",
    "explanation": "If the server never treats uploaded files as code and attackers can't choose names, the execution path is gone." }
] }
```
