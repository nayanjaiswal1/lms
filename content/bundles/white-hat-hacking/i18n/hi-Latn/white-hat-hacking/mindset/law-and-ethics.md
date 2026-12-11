## Ek hi rule: likhit permission

Penetration tester aur criminal mein sirf ek farak hai: **likhit authorisation**. Same tools, same
techniques, same exploits. Permission ke bina kisi aise system ko scan karna ya usme login karna jo
tumhara nahi hai, lagbhag har desh mein crime hai:

- **India:** IT Act 2000, section 43 (unauthorised access, nuksaan - civil penalty) aur section 66
  (wahi kaam beimaani ya fraud se - 3 saal tak jail). Section 66C identity theft cover karta hai,
  66F cyber terrorism.
- **USA:** Computer Fraud and Abuse Act (CFAA).
- **UK:** Computer Misuse Act 1990.

"Main bas test kar raha tha" aur "maine kuch badla nahi" defence nahi hain. "Server khula tha" bhi
nahi. Bina permission kisi aur ke system pe curiosity unauthorised access hi hai.

Practice ki legal jagahein: tumhari apni lab, jaan-boojh ke vulnerable banaye gaye machines (ye
course, TryHackMe, Hack The Box, PortSwigger Academy, VulnHub) aur bug bounty programs, unke
published scope ke andar.

```knowledge-check
{"questions": [{"id": "whh-law-perm-q1", "type": "mcq", "prompt": "Tum dekhte ho ki URL mein ID badalne pe college ka student portal doosre students ke marks dikha deta hai. White hat kya karega?", "options": [{"id": "a", "text": "Impact saabit karne ke liye sabke marks download karo"}, {"id": "b", "text": "Ruko, sirf jo dekha wahi likho, aur college ki IT/security team ko report karo"}, {"id": "c", "text": "Social media pe daalo taaki jaldi fix ho"}, {"id": "d", "text": "Aur bugs dhoondhne ke liye portal pe sqlmap chalao"}], "correct": "b", "explanation": "Tumhe test karne ki permission nahi hai, to galti se mili cheez pe ruk jao, extra data mat lo, aur private mein report karo. Isse zyaada kuch bhi unauthorised access hai."}]}
```

## Scope aur rules of engagement

Asli engagement kaagazi kaam se shuru hota hai:

- **Statement of work / contract:** tumhe kaun hire kar raha hai, tum kya deliver karoge.
- **Scope:** exactly kaunsi IP ranges, domains, apps aur accounts tum chhoo sakte ho. Baaki sab
  out of scope hai, chahe saaf-saaf related lage.
- **Rules of engagement (RoE):** testing ke ghante, mana ki gayi techniques (aksar denial of
  service, social engineering, physical access), kuch toot jaaye to kise call karna hai, mile hue
  sensitive data ka kya karna hai.
- **Authorisation letter:** us insaan ka sign kiya hua jo asal mein systems ka maalik hai.
  Ek developer cloud provider ke infrastructure ki testing authorise nahi kar sakta.

Scope ke jaal jo testers ko musibat mein daalte hain:

- Aisa domain jo related *dikhta* hai (`shopx.test.evil.com` evil.com ka hai).
- Target ki use ki hui third-party services (payment gateways, SaaS, CDNs).
- Aisi IP range jisme ek host saaf taur pe excluded hai.
- Pivoting: tumne in-scope server compromise kiya aur wo out-of-scope network tak pahunch sakta
  hai. Ruko aur poocho.

```knowledge-check
{"questions": [{"id": "whh-law-scope-q1", "type": "mcq", "prompt": "Scope kehta hai 10.10.0.0/24 in scope hai, par 10.10.0.5 out of scope hai. Tum kaunsa host scan kar sakte ho?", "options": [{"id": "a", "text": "10.10.0.5"}, {"id": "b", "text": "10.10.1.20"}, {"id": "c", "text": "10.10.0.77"}, {"id": "d", "text": "Teeno, ek hi company ke hain"}], "correct": "c", "explanation": "10.10.0.77 /24 ke andar hai aur excluded nahi hai. 10.10.0.5 saaf excluded hai; 10.10.1.20 doosre /24 mein hai."}]}
```

## Responsible disclosure aur bug bounties

Jab vulnerability mile:

1. Saboot milte hi exploit karna band karo. "Impact dikhane" ke liye databases dump mat karo; ek
   record (behtar hai tumhara apna test account) kaafi hai.
2. Maalik ko private mein report karo: unka bug bounty program, `security.txt`
   (`/.well-known/security.txt`), ya security contact. India mein CERT-In bhi reports leta hai.
3. Kisi bhi public write-up se pehle unhe fix karne ka time do (90 din common default hai), aur
   doosron ka data kabhi publish mat karo.

Bug bounty programs (HackerOne, Bugcrowd, Intigriti, aur kai Indian companies ke apne programs)
tumhe **safe harbour** dete hain: unke scope aur rules ke andar test karo aur wo legal action na
lene ka vaada karte hain. Ek bhi request bhejne se pehle har program ki policy padho.

```knowledge-check
{"questions": [{"id": "whh-law-disclose-q1", "type": "mcq", "prompt": "Jis company ka koi bug bounty page tumhe nahi pata, use bug report karne ka tareeka sabse pehle kahan dhoondhoge?", "options": [{"id": "a", "text": "https://company.example/.well-known/security.txt"}, {"id": "b", "text": "Unke Twitter replies"}, {"id": "c", "text": "Unke repo pe public GitHub issue"}, {"id": "d", "text": "CEO ka personal email"}], "correct": "a", "explanation": "security.txt (RFC 9116) wo standard jagah hai jahan company apna security contact aur disclosure policy publish karti hai. Public channels bug ko fix hone se pehle hi expose kar dete hain."}]}
```
