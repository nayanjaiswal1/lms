## CSRF kaise kaam karta hai

Browsers kisi site ki cookies us site ko jaane wali har request ke saath laga dete hain, chahe
request kisi *doosri* site ne trigger ki ho. Agar `bank.example` sirf session cookie ko saboot maan
ke state badalta hai, to `evil.example` ye host kar sakta hai:

```html
<form method="post" action="https://bank.example/transfer">
  <input type="hidden" name="to" value="attacker">
  <input type="hidden" name="amount" value="50000">
</form>
<script>document.forms[0].submit()</script>
```

Logged-in victim jo evil page kholta hai, wo ek asli, authenticated transfer bhej deta hai.
Attacker ko response kabhi nahi dikhta; use zaroorat bhi nahi.

```knowledge-check
{"questions": [{"id": "whh-csrf-how-q1", "type": "mcq", "prompt": "Attacker ko victim ki session cookie kabhi pata nahi chalti, phir bhi CSRF attack kyun kaam karta hai?", "options": [{"id": "a", "text": "Browser target site ki cookies forged request ke saath automatically laga deta hai"}, {"id": "b", "text": "Attacker cookie guess kar leta hai"}, {"id": "c", "text": "XSS pehle cookie chura leta hai"}, {"id": "d", "text": "Ye sirf HTTP pe chalta hai"}], "correct": "a", "explanation": "CSRF victim ka browser aur uske ambient credentials udhaar leta hai; cookie padhne ki kabhi zaroorat nahi."}]}
```

## Defences

- **SameSite cookies.** `SameSite=Lax` (attribute na ho to modern browsers mein default) cross-site
  POSTs pe cookies rokta hai; `Strict` saari cross-site requests pe rokta hai. Ise saaf-saaf set karo.
- **Anti-CSRF tokens.** Hidden field ya header mein ek random per-session (ya per-form) value jise
  server check karta hai. Attacker ka page use padh nahi sakta.
- State badalne wali requests pe **`Origin` / `Referer` check karo**.
- **GET pe kabhi state mat badlo.** `<img src=/account/delete>` ko JavaScript ki bhi zaroorat nahi.
- Jo APIs custom header (`Authorization: Bearer`, `X-CSRF-Token`) maangte hain wo plain form posts
  ke saamne exposed nahi hain, kyunki cross-site forms CORS preflight ke bina custom headers set
  nahi kar sakte.

```knowledge-check
{"questions": [{"id": "whh-csrf-fix-q1", "type": "mcq", "prompt": "Ek site GET /account/delete?confirm=yes se account delete karti hai. Kaunsi baat sach hai?", "options": [{"id": "a", "text": "SameSite=Lax ise poori tarah protect karta hai"}, {"id": "b", "text": "Ye simple <img> ya link se CSRF-able hai; state changes ko POST plus token/SameSite protection chahiye"}, {"id": "c", "text": "GET requests cookies nahi le ja sakti"}, {"id": "d", "text": "CSRF sirf forms pe asar karta hai"}], "correct": "b", "explanation": "Lax top-level GET navigations pe cookies bhejta hai, aur GET ko pehle hi state nahi badalni chahiye."}]}
```
