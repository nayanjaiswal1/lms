---
kind: lesson
stable_key: white-hat-hacking/client-side/xss
course: white-hat-hacking
section: client-side
section_title: 'Chapter 4: XSS, CSRF and Broken Access Control'
section_position: 4
title: Cross-Site Scripting (XSS)
estimated_minutes: 20
source:
  - OWASP Top 10 2021 A03 Injection (XSS)
  - OWASP XSS Prevention Cheat Sheet
  - PortSwigger Web Security Academy - Cross-site scripting
  - CWE-79
---

## What XSS is

Cross-site scripting happens when a site puts user input into a page without
encoding it, so the browser runs it as HTML or JavaScript **in the site's own
origin**. That script can read the page, call the site's APIs as the victim,
change what the victim sees, and read cookies not marked `HttpOnly`.

Three kinds:

- **Reflected:** the payload is in the request (`/search?q=<script>...`) and
  echoed straight back. The victim must click a crafted link.
- **Stored:** the payload is saved (comment, profile name, ticket) and served
  to everyone who views it. The most damaging kind.
- **DOM-based:** client-side JavaScript takes data from the URL or
  `postMessage` and writes it into the page with `innerHTML`, `document.write`
  or `eval`. The server may never see the payload.

```knowledge-check
{ "questions": [
  { "id": "whh-xss-kinds-q1", "type": "mcq",
    "prompt": "A support ticket's subject is shown unescaped on the agents' dashboard. Which XSS type is this, and who is at risk?",
    "options": [{"id":"a","text":"Reflected; only the attacker"},{"id":"b","text":"Stored; every support agent who opens the dashboard"},{"id":"c","text":"DOM-based; nobody"},{"id":"d","text":"Not XSS, it's SQL injection"}],
    "correct": "b",
    "explanation": "The payload is saved and served to other users, which is stored XSS, and here it targets privileged staff." }
] }
```

## Testing for XSS

Put a harmless, unique marker in every input, then look at where it appears
in the response and in which **context**:

| Context | Example | Breaks out with |
|---------|---------|-----------------|
| HTML body | `<p>MARK</p>` | `<img src=x onerror=alert(1)>` |
| Attribute | `<input value="MARK">` | `"><svg onload=alert(1)>` or `" autofocus onfocus=alert(1) x="` |
| JavaScript string | `var q = 'MARK';` | `';alert(1)//` |
| URL | `<a href="MARK">` | `javascript:alert(1)` |

`alert(document.domain)` is the standard proof: it shows which origin the
script runs in. Never use a payload that steals real users' data in a test.

```knowledge-check
{ "questions": [
  { "id": "whh-xss-context-q1", "type": "mcq",
    "prompt": "Your input lands inside <input value=\"HERE\">. Angle brackets are encoded, double quotes are not. Which payload can work?",
    "options": [{"id":"a","text":"<script>alert(1)</script>"},{"id":"b","text":"\" autofocus onfocus=alert(document.domain) x=\""},{"id":"c","text":"';alert(1)//"},{"id":"d","text":"None, encoding < and > is a full fix"}],
    "correct": "b",
    "explanation": "Inside an attribute you only need to close the quote and add an event handler; no angle brackets required. Encoding must match the context." }
] }
```

## Preventing XSS

1. **Context-aware output encoding.** Encode on output for where the data
   goes: HTML entities in the body and attributes, JavaScript string escaping
   in scripts, URL encoding in URLs. Templating engines (Jinja2, React JSX,
   Django, Go `html/template`) do this automatically; XSS creeps in through
   escape hatches like `|safe`, `dangerouslySetInnerHTML`, `v-html`,
   `innerHTML`.
2. **Sanitise when HTML is required** (rich-text comments) with a real
   sanitiser such as DOMPurify, never with regex.
3. **Content Security Policy** as a second layer:
   `Content-Security-Policy: default-src 'self'; script-src 'self'` blocks
   inline scripts and unknown origins.
4. **`HttpOnly` cookies** so script can't read session cookies (it can still
   act as the user, so this limits damage rather than fixing XSS).

```knowledge-check
{ "questions": [
  { "id": "whh-xss-fix-q1", "type": "mcq",
    "prompt": "A React app renders comments with dangerouslySetInnerHTML={{__html: comment}}. What is the right fix?",
    "options": [{"id":"a","text":"Render {comment} as normal JSX text, or sanitise with DOMPurify if HTML formatting is really needed"},{"id":"b","text":"Add a CSP and keep the code"},{"id":"c","text":"Strip the word 'script' from comments"},{"id":"d","text":"Mark the session cookie Secure"}],
    "correct": "a",
    "explanation": "JSX text is encoded by default. Blocklisting 'script' misses event handlers; CSP and cookie flags are extra layers, not the fix." }
] }
```
