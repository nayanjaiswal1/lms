## Number one web risk

Broken access control OWASP Top 10 (2021) mein A01 hai: test ki gayi 94% applications mein mila.
Do sawaal aapas mein mix ho jaate hain:

- **Authentication:** tum kaun ho? (login)
- **Authorisation:** kya *tumhe* *us* object pe *ye* karne ki ijaazat hai?

Ek app ka login perfect ho sakta hai aur phir bhi koi bhi logged-in user kisi ka bhi data padh sakta hai.

```knowledge-check
{"questions": [{"id": "whh-ac-authz-q1", "type": "mcq", "prompt": "GET /api/invoices/1043 logged out hone pe 401 deta hai, par koi bhi logged-in user koi bhi invoice padh sakta hai. Kya missing hai?", "options": [{"id": "a", "text": "Authentication"}, {"id": "b", "text": "Authorisation - check ki invoice caller ka hai"}, {"id": "c", "text": "HTTPS"}, {"id": "d", "text": "Rate limiting"}], "correct": "b", "explanation": "401 dikhata hai ki authentication chal raha hai. Missing ownership check authorisation flaw (IDOR) hai."}]}
```

## IDOR aur uske rishtedaar

**IDOR (insecure direct object reference):** client object ko id se maangta hai aur server ownership
check kiye bina de deta hai.

```
GET /api/orders/1001        -> mera
GET /api/orders/1000        -> kisi aur ka
```

Kahan dekhna hai: numeric ids, JSON bodies mein ids, file names
(`/download?file=invoice_1001.pdf`), GraphQL queries mein ids. UUIDs guess karna mushkil banate hain
par access control **nahi** hain: wo URLs, logs aur doosre API responses mein leak hote hain.

Related flaws:

- **Vertical escalation:** normal user admin-only endpoints (`/api/admin/users`) call kar leta hai
  kyunki button sirf UI mein chhupa hai.
- **Mass assignment:** profile update mein `{"role":"admin"}` bhejna jo aankh band karke saare
  fields model mein copy kar deta hai.
- **Method confusion:** `GET` check hota hai, usi path pe `PUT`/`DELETE` nahi.

Testing tip: do accounts (A aur B) do browsers ya do Burp sessions mein use karo aur A ki har request
B ke session se replay karo.

```knowledge-check
{"questions": [{"id": "whh-ac-idor-q1", "type": "mcq", "prompt": "Ek API numeric ids se random UUIDs pe chala gaya. Kya IDOR fix ho gaya?", "options": [{"id": "a", "text": "Haan, UUIDs guess nahi ho sakte"}, {"id": "b", "text": "Nahi - UUIDs guessing kam karte hain par kahin aur leak hote hain; server ko har request pe ownership check karni hi padegi"}, {"id": "c", "text": "Haan, agar HTTPS use ho"}, {"id": "d", "text": "Sirf GET requests ke liye"}], "correct": "b", "explanation": "Guess na ho sakne wali ids sirf chhupaana hai. Har object access pe authorisation server-side enforce honi chahiye."}]}
```

## Access control theek karna

- **Ek server-side layer** mein enforce karo (middleware, policy functions), default deny rakho, aur
  objects **user tak scoped** dhoondho:
  `SELECT * FROM orders WHERE id = $1 AND user_id = $2`.
- Client ki bheji ids, roles ya prices pe kabhi bharosa mat karo. Identity session se lo, request
  field se nahi.
- Allowlist karo ki request kaunse fields update kar sakti hai (mass assignment rokta hai).
- Negative case ke tests likho: "user B ko A ke object pe 403/404 milta hai".
- Authorisation failures log karo; ek user ke bahut saare failures chalta hua attack hai.

```knowledge-check
{"questions": [{"id": "whh-ac-fix-q1", "type": "mcq", "prompt": "Order load karte waqt kaunsa query pattern IDOR ko sabse achhe se rokta hai?", "options": [{"id": "a", "text": "SELECT * FROM orders WHERE id = $1, phir agar user ka nahi hai to UI mein order chhupa do"}, {"id": "b", "text": "SELECT * FROM orders WHERE id = $1 AND user_id = $2 (user id session se)"}, {"id": "c", "text": "SELECT * FROM orders WHERE id = $1 AND user_id = $2 (user id request body se)"}, {"id": "d", "text": "base64-encoded ids use karo"}], "correct": "b", "explanation": "Lookup ko session ke user tak scope karne se doosre user ka order milta hi nahi. Request body ki user id attacker ke control mein hai."}]}
```
