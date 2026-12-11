## Session cookies sahi tareeke se

Session id jab tak zinda hai, password jitni keemti hai. Checklist:

- CSPRNG se lambi aur random (128+ bits).
- Cookie flags: `Secure`, `HttpOnly`, `SameSite=Lax` ya `Strict`.
- **Login ke baad nayi id** (session fixation rokta hai) aur logout aur password change pe invalidate.
- Idle aur absolute timeouts.

```knowledge-check
{"questions": [{"id": "whh-sess-fix-q1", "type": "mcq", "prompt": "Ek app login se pehle aur baad same session id rakhta hai. Isse kaunsa attack possible hota hai?", "options": [{"id": "a", "text": "Session fixation - attacker ek known id daalta hai, victim login karta hai, attacker use dobara use karta hai"}, {"id": "b", "text": "SQL injection"}, {"id": "c", "text": "SSRF"}, {"id": "d", "text": "Clickjacking"}], "correct": "a", "explanation": "Login pe id rotate karne se daali gayi koi bhi id bekaar ho jaati hai."}]}
```

## JWT ka dhaancha aur classic bugs

JWT `header.payload.signature` hai, har hissa base64url-encoded. Payload **koi bhi padh sakta hai**:
usme kabhi secrets mat daalo.

```text
{"alg":"HS256","typ":"JWT"} . {"sub":"priya","role":"user","exp":1767225600} . <signature>
```

Testers jo bugs dhoondhte hain:

1. **Kamzor HS256 secret:** signature shared secret wala HMAC hai. Ek valid token se secrets offline
   guess karo; hit mila to koi bhi claims sign kar sakte ho.
2. **`alg: none`:** purani libraries unsigned tokens accept kar leti thin.
3. **Algorithm confusion:** RS256 expect karne wala server HS256 accept kar leta hai aur *public*
   key ko HMAC secret ki tarah use karta hai.
4. **Expiry check nahi / `exp` nahi.**
5. **`kid` / `jku` header injection:** token server ko batata hai ki uski key kahan milegi.
6. Server-side checks ke bina **authorisation ke liye claims pe bharosa** (jaise `"role":"admin"` hi
   sab tay karta hai).

```knowledge-check
{"questions": [{"id": "whh-jwt-bugs-q1", "type": "mcq", "prompt": "Secret 'shopx2024' se sign hua HS256 token valid signature hone ke bawajood khatarnaak kyun hai?", "options": [{"id": "a", "text": "Kyunki HS256 encrypted hai"}, {"id": "b", "text": "Ek token wala koi bhi wordlist se offline secret guess kar sakta hai, phir kisi bhi claims ke saath tokens sign kar sakta hai"}, {"id": "c", "text": "Kyunki payload bahut lamba hai"}, {"id": "d", "text": "Ye khatarnaak nahi hai"}], "correct": "b", "explanation": "Offline guessing unlimited hai aur server ko dikhti nahi. Secret lambe random bytes (256 bits+) hona chahiye."}]}
```

## Secure JWT use

- Verification pe algorithm pin karo (`algorithms=["RS256"]`), token se kabhi mat padho.
- HS256 secrets: secrets manager se 32+ random bytes. Jab bahut services verify karein to asymmetric
  (RS256/EdDSA) prefer karo.
- Refresh tokens ke saath chhota `exp` (minutes); revocation ka raasta rakho (`jti` ki denylist, ya
  high-risk apps ke liye server-side sessions).
- `iss`, `aud`, `exp`, `nbf` validate karo.

```knowledge-check
{"questions": [{"id": "whh-jwt-secure-q1", "type": "mcq", "prompt": "PyJWT mein kaunsi verification call sahi hai?", "options": [{"id": "a", "text": "jwt.decode(token, key, algorithms=[\"RS256\"], audience=\"shopx-api\")"}, {"id": "b", "text": "jwt.decode(token, options={\"verify_signature\": False})"}, {"id": "c", "text": "jwt.decode(token, key, algorithms=jwt.get_unverified_header(token)[\"alg\"])"}, {"id": "d", "text": "payload ko base64-decode karke us pe bharosa karo"}], "correct": "a", "explanation": "Algorithm pin karna aur audience check karna alg confusion aur services ke paar token reuse rokta hai."}]}
```
