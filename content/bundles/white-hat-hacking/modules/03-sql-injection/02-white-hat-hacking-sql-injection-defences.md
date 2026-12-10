---
kind: lesson
stable_key: white-hat-hacking/sql-injection/defences
course: white-hat-hacking
section: sql-injection
section_title: 'Chapter 3: SQL Injection'
section_position: 3
title: Fixing SQL Injection Properly
position: 2
estimated_minutes: 15
source:
  - OWASP SQL Injection Prevention Cheat Sheet
  - CWE-89
---

## Parameterized queries: the fix

Send the SQL text and the data **separately**. The driver never splices your
data into the code, so a quote is just a character.

```text
# vulnerable
conn.execute(f"SELECT * FROM users WHERE username = '{u}'")

# fixed
conn.execute("SELECT * FROM users WHERE username = ?", (u,))
```

```text
// node-postgres
await pool.query("SELECT * FROM users WHERE username = $1", [u]);
```

```text
PreparedStatement ps = conn.prepareStatement("SELECT * FROM users WHERE username = ?");
ps.setString(1, u);
```

```text
row := db.QueryRow("SELECT id FROM users WHERE username = $1", u)
```

ORMs (Django ORM, SQLAlchemy, Hibernate, GORM) parameterize for you, until
someone uses their raw-SQL escape hatch with string formatting
(`.raw(f"...")`, `Sequelize.literal`). Grep for those in code reviews.

```knowledge-check
{ "questions": [
  { "id": "whh-sqlfix-param-q1", "type": "mcq",
    "prompt": "Which line is safe from SQL injection?",
    "options": [{"id":"a","text":"cur.execute(\"SELECT * FROM t WHERE id = %s\" % uid)"},{"id":"b","text":"cur.execute(\"SELECT * FROM t WHERE id = %s\", (uid,))"},{"id":"c","text":"cur.execute(f\"SELECT * FROM t WHERE id = {uid}\")"},{"id":"d","text":"cur.execute(\"SELECT * FROM t WHERE id = \" + str(uid))"}],
    "correct": "b",
    "explanation": "Only b passes uid as a separate parameter. a looks similar but uses Python's % operator, formatting the string before the driver sees it." }
] }
```

## What placeholders can't do, and defence in depth

Placeholders work for **values**, not identifiers. You cannot write
`ORDER BY ?` or `FROM ?`. For a user-chosen sort column, use an allowlist:

```text
allowed = {"name": "name", "price": "price"}
col = allowed.get(request_sort, "name")
query = f"SELECT * FROM products ORDER BY {col}"
```

Layers on top of the real fix:

- **Least privilege:** the app's DB user can't `DROP`, can't read other
  schemas, isn't a superuser.
- **No verbose errors** to users; log them server side.
- **WAF** rules catch common payloads but are routinely bypassed
  (`UNION/**/SELECT`, case changes, encodings). A WAF is a speed bump, never
  the fix.
- **Escaping / blocklisting quotes:** fragile, character-set bugs, numeric
  contexts need no quotes at all. Don't.

```knowledge-check
{ "questions": [
  { "id": "whh-sqlfix-depth-q1", "type": "mcq",
    "prompt": "A user picks the sort column via ?sort=price. How do you make ORDER BY safe?",
    "options": [{"id":"a","text":"ORDER BY ? with a placeholder"},{"id":"b","text":"Map the input against an allowlist of known column names and use the matched constant"},{"id":"c","text":"Strip quotes from the input"},{"id":"d","text":"Rely on the WAF"}],
    "correct": "b",
    "explanation": "Identifiers can't be parameters. An allowlist means user input never reaches the SQL text at all." }
] }
```
