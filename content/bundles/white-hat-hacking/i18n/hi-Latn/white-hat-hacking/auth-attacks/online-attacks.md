## Login attack ke teen prakaar

- **Brute force:** ek account pe bahut saare passwords. Lockout ya rate limits se rukta hai.
- **Password spraying:** ek-do common passwords (`Welcome@123`, `Company2024!`) *bahut saare*
  accounts pe, per-account lockout threshold ke neeche reh ke. Corporate VPNs aur Office 365 pe
  bahut asardaar.
- **Credential stuffing:** *doosri* sites se leak hue username/password pairs, bade paimaane pe
  replay. Kaam karta hai kyunki log passwords dohraate hain.

```knowledge-check
{"questions": [{"id": "whh-online-kinds-q1", "type": "mcq", "prompt": "Attacker 3,000 employee accounts pe ek-ek baar 'Summer2024!' try karta hai. 5 failures ke baad wala lockout kabhi trigger nahi hota. Ye kya hai?", "options": [{"id": "a", "text": "Brute force"}, {"id": "b", "text": "Password spraying"}, {"id": "c", "text": "Credential stuffing"}, {"id": "d", "text": "Phishing"}], "correct": "b", "explanation": "Ek password, bahut accounts: spraying. Detection ko accounts ke paar dekhna padta hai, jaise ek source se ya ek password ke bahut failures."}]}
```

## hydra se login forms test karna

**Sirf** scope wale systems pe, aur rules of engagement check karo: kai clients aisi koi bhi cheez
mana karte hain jo asli users ko lock out kar de.

```bash
hydra -l admin -P passwords.txt -s 8080 10.10.0.7 http-post-form \
  "/login:username=^USER^&password=^PASS^:F=Invalid"
hydra -L users.txt -p 'Welcome@123' ssh://10.10.0.7      # SSH pe spraying
```

`^USER^` aur `^PASS^` har attempt mein replace hote hain; `F=` wo text hai jo sirf failure pe dikhta
hai (ya success ke text ke liye `S=`). Dono dhoondhne ke liye pehle khud galat login submit karo aur
response padho.

```knowledge-check
{"questions": [{"id": "whh-online-hydra-q1", "type": "mcq", "prompt": "hydra ke http-post-form syntax mein F=Invalid kya hai?", "options": [{"id": "a", "text": "Password ka field name"}, {"id": "b", "text": "Wo string jo login fail hone pe response mein aati hai, failures ko successes se alag karne ke liye"}, {"id": "c", "text": "Output file"}, {"id": "d", "text": "Threads ki ginti"}], "correct": "b", "explanation": "hydra ko failure pehchaanne ka tareeka chahiye; jis response mein wo text nahi, use hit maana jaata hai."}]}
```

## Defences

- **MFA** (phishing-resistant FIDO2/passkeys sabse achhe; TOTP achha; SMS sabse kamzor).
- Har account *aur* har source pe **rate limiting**, badhte delays ke saath.
- Sign-up aur login pe **breached-password checks**.
- **Detection:** ek IP ya ASN se bahut accounts pe bahut failures pe alert, aur impossible travel pe.
- "Aisa user nahi" aur "galat password" ke liye same generic error, taaki usernames enumerate na hon.

```knowledge-check
{"questions": [{"id": "whh-online-def-q1", "type": "mcq", "prompt": "Credential stuffing ko kaunsa control sabse achhe se harata hai?", "options": [{"id": "a", "text": "Password ki minimum length badhana"}, {"id": "b", "text": "Multi-factor authentication"}, {"id": "c", "text": "HTTPS"}, {"id": "d", "text": "Login page ka URL chhupana"}], "correct": "b", "explanation": "Stuffed passwords sahi passwords hain. Sirf second factor hi sahi password ko kaafi hone se rokta hai."}]}
```
