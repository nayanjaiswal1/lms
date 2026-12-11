---
kind: lesson
stable_key: white-hat-hacking/sql-injection/how-sqli-works
course: white-hat-hacking
section: sql-injection
section_title: 'Chapter 3: SQL Injection'
section_position: 3
title: How SQL Injection Works
estimated_minutes: 20
source:
  - OWASP Top 10 2021 A03 Injection
  - PortSwigger Web Security Academy - SQL injection
  - CWE-89
---

## Data that becomes code

SQL injection happens when user input is glued into a SQL string, so the
database cannot tell your data from the developer's code.

```text
query = "SELECT * FROM users WHERE username = '" + username + "' AND password = '" + password + "'"
```

Type `priya` and `chai4ever` and the database runs:

```sql
SELECT * FROM users WHERE username = 'priya' AND password = 'chai4ever'
```

Type `admin'-- ` as the username and it runs:

```sql
SELECT * FROM users WHERE username = 'admin'-- ' AND password = 'anything'
```

The quote closes the string early, and `--` starts a comment, so the password
check disappears. You are admin. Injection is still in the OWASP Top 10
(A03:2021) and behind breaches from Heartland to MOVEit (2023).

```knowledge-check
{ "questions": [
  { "id": "whh-sqli-basic-q1", "type": "mcq",
    "prompt": "In the payload admin'-- , what does the -- do?",
    "options": [{"id":"a","text":"Subtracts from the user id"},{"id":"b","text":"Starts a SQL comment, so the rest of the developer's query (the password check) is ignored"},{"id":"c","text":"Ends the HTTP request"},{"id":"d","text":"Escapes the quote"}],
    "correct": "b",
    "explanation": "-- (followed by a space in MySQL) comments out everything after it on that line." }
] }
```

## Finding injection points

Every input that might reach a query: form fields, URL parameters, JSON
bodies, cookies, HTTP headers (User-Agent and X-Forwarded-For get logged to
databases too).

Classic probes and what they reveal:

| Input | If injectable |
|-------|---------------|
| `'` | SQL syntax error, or a 500 response |
| `''` | error disappears (two quotes = escaped quote) |
| `' OR '1'='1` | more rows / logged in |
| `' AND '1'='2` | fewer or no rows |
| `1 AND 1=1` vs `1 AND 1=2` | same page vs different page (numeric parameter) |
| `'; SELECT pg_sleep(5)--` | 5-second delay (time based) |

A verbose error like `SQL error: unrecognized token` is itself a finding: it
proves injection and leaks the query structure.

```knowledge-check
{ "questions": [
  { "id": "whh-sqli-find-q1", "type": "mcq",
    "prompt": "?id=5 AND 1=1 shows the product page; ?id=5 AND 1=2 shows 'not found'. What have you learned?",
    "options": [{"id":"a","text":"Nothing, the page is broken"},{"id":"b","text":"The id parameter is injected into a SQL WHERE clause - a boolean-based injection"},{"id":"c","text":"The site uses NoSQL"},{"id":"d","text":"The site is protected by a WAF"}],
    "correct": "b",
    "explanation": "Your true/false conditions changed the result, so they were evaluated by the database." }
] }
```

## Types of SQL injection

- **In-band, error based:** the error message shows data or structure.
- **In-band, UNION based:** your extra `SELECT` rows appear in the page
  (next lesson).
- **Blind, boolean based:** the page only differs between true and false;
  you extract data one yes/no question at a time
  (`AND substr(password,1,1)='a'`).
- **Blind, time based:** no visible difference at all, so you make the
  database sleep when a condition is true.
- **Out-of-band:** the database makes a DNS or HTTP request to your server
  carrying the data (needs specific DB features).
- **Second order:** the payload is stored safely, then used unsafely later
  (e.g. a username used in a later admin query).

```knowledge-check
{ "questions": [
  { "id": "whh-sqli-types-q1", "type": "mcq",
    "prompt": "A page looks identical whatever you inject, but '; SELECT pg_sleep(10)-- makes it take 10 seconds. What kind of SQL injection is it?",
    "options": [{"id":"a","text":"UNION based"},{"id":"b","text":"Error based"},{"id":"c","text":"Time-based blind"},{"id":"d","text":"Not injectable"}],
    "correct": "c",
    "explanation": "The only signal is response time, the definition of time-based blind injection." }
] }
```
