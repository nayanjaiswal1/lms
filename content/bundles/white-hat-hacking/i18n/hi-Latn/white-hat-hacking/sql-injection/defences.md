## Parameterized queries: asli fix

SQL text aur data **alag alag** bhejo. Driver tumhara data kabhi code mein nahi jodta, to quote bas
ek character hai.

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

ORMs (Django ORM, SQLAlchemy, Hibernate, GORM) tumhare liye parameterize karte hain, jab tak koi
unka raw-SQL wala raasta string formatting ke saath use na kare (`.raw(f"...")`,
`Sequelize.literal`). Code reviews mein inhe grep karo.

```knowledge-check
{"questions": [{"id": "whh-sqlfix-param-q1", "type": "mcq", "prompt": "Kaunsi line SQL injection se safe hai?", "options": [{"id": "a", "text": "cur.execute(\"SELECT * FROM t WHERE id = %s\" % uid)"}, {"id": "b", "text": "cur.execute(\"SELECT * FROM t WHERE id = %s\", (uid,))"}, {"id": "c", "text": "cur.execute(f\"SELECT * FROM t WHERE id = {uid}\")"}, {"id": "d", "text": "cur.execute(\"SELECT * FROM t WHERE id = \" + str(uid))"}], "correct": "b", "explanation": "Sirf b uid ko alag parameter ki tarah bhejta hai. a milta-julta dikhta hai par Python ka % operator use karta hai, jo driver ke dekhne se pehle string format kar deta hai."}]}
```

## Placeholders kya nahi kar sakte, aur defence in depth

Placeholders **values** ke liye kaam karte hain, identifiers ke liye nahi. Tum `ORDER BY ?` ya
`FROM ?` nahi likh sakte. User ke chune sort column ke liye allowlist use karo:

```text
allowed = {"name": "name", "price": "price"}
col = allowed.get(request_sort, "name")
query = f"SELECT * FROM products ORDER BY {col}"
```

Asli fix ke upar ki layers:

- **Least privilege:** app ka DB user `DROP` nahi kar sakta, doosre schemas nahi padh sakta,
  superuser nahi hai.
- Users ko **verbose errors nahi**; unhe server side log karo.
- **WAF** rules common payloads pakadte hain par roz bypass hote hain (`UNION/**/SELECT`, case
  badalna, encodings). WAF speed breaker hai, fix kabhi nahi.
- **Quotes ko escape / blocklist karna:** kamzor, character-set bugs, numeric contexts mein quotes
  ki zaroorat hi nahi. Mat karo.

```knowledge-check
{"questions": [{"id": "whh-sqlfix-depth-q1", "type": "mcq", "prompt": "User ?sort=price se sort column chunta hai. ORDER BY ko safe kaise banaoge?", "options": [{"id": "a", "text": "Placeholder ke saath ORDER BY ?"}, {"id": "b", "text": "Input ko known column names ki allowlist se match karo aur matched constant use karo"}, {"id": "c", "text": "Input se quotes hata do"}, {"id": "d", "text": "WAF pe bharosa karo"}], "correct": "b", "explanation": "Identifiers parameters nahi ho sakte. Allowlist ka matlab user input SQL text tak kabhi pahunchta hi nahi."}]}
```
