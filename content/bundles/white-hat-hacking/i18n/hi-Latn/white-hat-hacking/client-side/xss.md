## XSS kya hai

Cross-site scripting tab hota hai jab site user input ko bina encode kiye page mein daal deti hai,
aur browser use **site ke apne origin mein** HTML ya JavaScript ki tarah chala deta hai. Wo script
page padh sakta hai, victim ban ke site ke APIs call kar sakta hai, victim ko jo dikhta hai wo badal
sakta hai, aur `HttpOnly` mark na ki gayi cookies padh sakta hai.

Teen prakaar:

- **Reflected:** payload request mein hai (`/search?q=<script>...`) aur seedha wapas aa jaata hai.
  Victim ko bana hua link click karna padta hai.
- **Stored:** payload save hota hai (comment, profile name, ticket) aur use dekhne wale har insaan
  ko serve hota hai. Sabse nuksaandeh prakaar.
- **DOM-based:** client-side JavaScript URL ya `postMessage` se data leke use `innerHTML`,
  `document.write` ya `eval` se page mein likh deta hai. Server ko payload shayad kabhi dikhe hi nahi.

```knowledge-check
{"questions": [{"id": "whh-xss-kinds-q1", "type": "mcq", "prompt": "Support ticket ka subject agents ke dashboard pe bina escape kiye dikhta hai. Ye kaunsa XSS hai, aur khatra kisko hai?", "options": [{"id": "a", "text": "Reflected; sirf attacker ko"}, {"id": "b", "text": "Stored; dashboard kholne wale har support agent ko"}, {"id": "c", "text": "DOM-based; kisi ko nahi"}, {"id": "d", "text": "XSS nahi, SQL injection hai"}], "correct": "b", "explanation": "Payload save hoke doosre users ko serve hota hai, ye stored XSS hai, aur yahan ye privileged staff ko target karta hai."}]}
```

## XSS ki testing

Har input mein ek harmless, unique marker daalo, phir dekho response mein wo kahan aur kis
**context** mein dikhta hai:

| Context | Example | Bahar nikalne ka tareeka |
|---------|---------|-----------------|
| HTML body | `<p>MARK</p>` | `<img src=x onerror=alert(1)>` |
| Attribute | `<input value="MARK">` | `"><svg onload=alert(1)>` ya `" autofocus onfocus=alert(1) x="` |
| JavaScript string | `var q = 'MARK';` | `';alert(1)//` |
| URL | `<a href="MARK">` | `javascript:alert(1)` |

`alert(document.domain)` standard proof hai: ye dikhata hai ki script kis origin mein chal raha hai.
Test mein kabhi aisa payload mat use karo jo asli users ka data chura le.

```knowledge-check
{"questions": [{"id": "whh-xss-context-q1", "type": "mcq", "prompt": "Tumhara input <input value=\"HERE\"> ke andar aata hai. Angle brackets encode hote hain, double quotes nahi. Kaunsa payload chal sakta hai?", "options": [{"id": "a", "text": "<script>alert(1)</script>"}, {"id": "b", "text": "\" autofocus onfocus=alert(document.domain) x=\""}, {"id": "c", "text": "';alert(1)//"}, {"id": "d", "text": "Koi nahi, < aur > encode karna poora fix hai"}], "correct": "b", "explanation": "Attribute ke andar bas quote band karke event handler jodna hai; angle brackets ki zaroorat nahi. Encoding context ke hisaab se honi chahiye."}]}
```

## XSS rokna

1. **Context-aware output encoding.** Output pe data jahan jaa raha hai uske hisaab se encode karo:
   body aur attributes mein HTML entities, scripts mein JavaScript string escaping, URLs mein URL
   encoding. Templating engines (Jinja2, React JSX, Django, Go `html/template`) ye automatically
   karte hain; XSS `|safe`, `dangerouslySetInnerHTML`, `v-html`, `innerHTML` jaise chor darwaazon
   se ghusta hai.
2. **Jab HTML zaroori ho** (rich-text comments) to DOMPurify jaise asli sanitiser se **sanitise
   karo**, regex se kabhi nahi.
3. Doosri layer ke roop mein **Content Security Policy**:
   `Content-Security-Policy: default-src 'self'; script-src 'self'` inline scripts aur anjaan
   origins block karta hai.
4. **`HttpOnly` cookies** taaki script session cookies na padh sake (wo phir bhi user ban ke kaam
   kar sakta hai, to ye nuksaan kam karta hai, XSS theek nahi karta).

```knowledge-check
{"questions": [{"id": "whh-xss-fix-q1", "type": "mcq", "prompt": "Ek React app comments ko dangerouslySetInnerHTML={{__html: comment}} se render karta hai. Sahi fix kya hai?", "options": [{"id": "a", "text": "{comment} ko normal JSX text ki tarah render karo, ya agar HTML formatting sach mein chahiye to DOMPurify se sanitise karo"}, {"id": "b", "text": "CSP jodo aur code waisa hi rakho"}, {"id": "c", "text": "Comments se 'script' shabd hata do"}, {"id": "d", "text": "Session cookie ko Secure mark karo"}], "correct": "a", "explanation": "JSX text default se encode hota hai. 'script' blocklist karna event handlers chhod deta hai; CSP aur cookie flags extra layers hain, fix nahi."}]}
```
