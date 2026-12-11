---
kind: lesson
stable_key: white-hat-hacking/client-side/csrf
course: white-hat-hacking
section: client-side
section_title: 'Chapter 4: XSS, CSRF and Broken Access Control'
section_position: 4
title: Cross-Site Request Forgery (CSRF)
position: 1
estimated_minutes: 15
source:
  - OWASP CSRF Prevention Cheat Sheet
  - MDN - SameSite cookies
  - CWE-352
---

## How CSRF works

Browsers attach a site's cookies to every request sent to that site, even when
the request is triggered by a *different* site. If `bank.example` changes
state with only the session cookie as proof, then `evil.example` can host:

```html
<form method="post" action="https://bank.example/transfer">
  <input type="hidden" name="to" value="attacker">
  <input type="hidden" name="amount" value="50000">
</form>
<script>document.forms[0].submit()</script>
```

A logged-in victim who opens the evil page sends a real, authenticated
transfer. The attacker never sees the response; they don't need to.

```knowledge-check
{ "questions": [
  { "id": "whh-csrf-how-q1", "type": "mcq",
    "prompt": "Why does a CSRF attack work even though the attacker never learns the victim's session cookie?",
    "options": [{"id":"a","text":"The browser attaches the target site's cookies automatically to the forged request"},{"id":"b","text":"The attacker guesses the cookie"},{"id":"c","text":"XSS steals the cookie first"},{"id":"d","text":"It only works over HTTP"}],
    "correct": "a",
    "explanation": "CSRF borrows the victim's browser and its ambient credentials; reading the cookie is never needed." }
] }
```

## Defences

- **SameSite cookies.** `SameSite=Lax` (the default in modern browsers when
  the attribute is absent) stops cookies on cross-site POSTs; `Strict` stops
  them on all cross-site requests. Set it explicitly.
- **Anti-CSRF tokens.** A random per-session (or per-form) value in a hidden
  field or header that the server checks. The attacker's page can't read it.
- **Check `Origin` / `Referer`** on state-changing requests.
- **Never change state on GET.** `<img src=/account/delete>` needs no
  JavaScript at all.
- APIs that require a custom header (`Authorization: Bearer`, `X-CSRF-Token`)
  are not exposed to plain form posts, because cross-site forms cannot set
  custom headers without a CORS preflight.

```knowledge-check
{ "questions": [
  { "id": "whh-csrf-fix-q1", "type": "mcq",
    "prompt": "A site deletes an account with GET /account/delete?confirm=yes. Which statement is true?",
    "options": [{"id":"a","text":"SameSite=Lax fully protects it"},{"id":"b","text":"It is CSRF-able with a simple <img> or link; state changes must use POST plus token/SameSite protection"},{"id":"c","text":"GET requests cannot carry cookies"},{"id":"d","text":"CSRF only affects forms"}],
    "correct": "b",
    "explanation": "Lax still sends cookies on top-level GET navigations, and GET should never change state in the first place." }
] }
```
