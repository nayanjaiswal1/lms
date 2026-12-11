## Data jo code ban jaata hai

SQL injection tab hota hai jab user input ko SQL string mein chipka diya jaata hai, aur database
tumhare data aur developer ke code mein farak nahi kar paata.

```text
query = "SELECT * FROM users WHERE username = '" + username + "' AND password = '" + password + "'"
```

`priya` aur `chai4ever` type karo to database chalata hai:

```sql
SELECT * FROM users WHERE username = 'priya' AND password = 'chai4ever'
```

Username mein `admin'-- ` type karo to chalta hai:

```sql
SELECT * FROM users WHERE username = 'admin'-- ' AND password = 'anything'
```

Quote string ko jaldi band kar deta hai, aur `--` comment shuru karta hai, to password check gayab.
Tum admin ho. Injection abhi bhi OWASP Top 10 (A03:2021) mein hai aur Heartland se MOVEit (2023)
tak ke breaches ke peeche hai.

```knowledge-check
{"questions": [{"id": "whh-sqli-basic-q1", "type": "mcq", "prompt": "Payload admin'-- mein -- kya karta hai?", "options": [{"id": "a", "text": "User id mein se ghata deta hai"}, {"id": "b", "text": "SQL comment shuru karta hai, to developer ki baaki query (password check) ignore ho jaati hai"}, {"id": "c", "text": "HTTP request khatam karta hai"}, {"id": "d", "text": "Quote ko escape karta hai"}], "correct": "b", "explanation": "-- (MySQL mein space ke saath) us line pe uske baad ka sab kuch comment kar deta hai."}]}
```

## Injection points dhoondhna

Har input jo query tak pahunch sakta hai: form fields, URL parameters, JSON bodies, cookies, HTTP
headers (User-Agent aur X-Forwarded-For bhi databases mein log hote hain).

Classic probes aur wo kya dikhate hain:

| Input | Agar injectable hai |
|-------|---------------|
| `'` | SQL syntax error, ya 500 response |
| `''` | error gayab (do quotes = escaped quote) |
| `' OR '1'='1` | zyaada rows / logged in |
| `' AND '1'='2` | kam ya koi rows nahi |
| `1 AND 1=1` vs `1 AND 1=2` | same page vs alag page (numeric parameter) |
| `'; SELECT pg_sleep(5)--` | 5 second ki deri (time based) |

`SQL error: unrecognized token` jaisa verbose error khud ek finding hai: injection saabit karta hai
aur query ka dhaancha leak karta hai.

```knowledge-check
{"questions": [{"id": "whh-sqli-find-q1", "type": "mcq", "prompt": "?id=5 AND 1=1 product page dikhata hai; ?id=5 AND 1=2 'not found' dikhata hai. Tumne kya seekha?", "options": [{"id": "a", "text": "Kuch nahi, page toota hua hai"}, {"id": "b", "text": "id parameter SQL WHERE clause mein inject hota hai - boolean-based injection"}, {"id": "c", "text": "Site NoSQL use karti hai"}, {"id": "d", "text": "Site WAF se protected hai"}], "correct": "b", "explanation": "Tumhari true/false conditions ne result badla, matlab database ne unhe evaluate kiya."}]}
```

## SQL injection ke prakaar

- **In-band, error based:** error message data ya dhaancha dikhata hai.
- **In-band, UNION based:** tumhari extra `SELECT` rows page pe dikhti hain (agla lesson).
- **Blind, boolean based:** page sirf true aur false mein alag hota hai; tum ek-ek haan/na sawaal
  se data nikaalte ho (`AND substr(password,1,1)='a'`).
- **Blind, time based:** koi dikhne wala farak nahi, to condition true hone pe database ko sula
  dete ho.
- **Out-of-band:** database data ke saath tumhare server ko DNS ya HTTP request bhejta hai (khaas
  DB features chahiye).
- **Second order:** payload safe tareeke se store hota hai, phir baad mein unsafe tareeke se use
  hota hai (jaise username baad ki admin query mein use hua).

```knowledge-check
{"questions": [{"id": "whh-sqli-types-q1", "type": "mcq", "prompt": "Kuch bhi inject karo page same dikhta hai, par '; SELECT pg_sleep(10)-- se 10 second lagte hain. Ye kaunsa SQL injection hai?", "options": [{"id": "a", "text": "UNION based"}, {"id": "b", "text": "Error based"}, {"id": "c", "text": "Time-based blind"}, {"id": "d", "text": "Injectable nahi"}], "correct": "c", "explanation": "Sirf response time hi signal hai, yahi time-based blind injection ki definition hai."}]}
```
