## Hashes, salts aur slow functions

Systems ko passwords kabhi store nahi karne chahiye, sirf **hash**: password ka ek one-way function.
Login pe system jo tumne type kiya uska hash banata hai aur compare karta hai.

- **Fast hashes** (MD5, SHA-1, SHA-256) speed ke liye bane hain. Ek GPU har second arbon MD5
  guesses try karta hai. Passwords ke liye galat.
- **Salt:** har hash ke saath store hui ek random value, taaki same password wale do users ke hash
  alag hon aur pehle se bane tables (rainbow tables) bekaar ho jaayein.
- **Slow, salted KDFs:** bcrypt, scrypt, Argon2id, high iteration count wala PBKDF2. Har guess mein
  asli time aur memory lagti hai.

Linux pe `/etc/shadow` crypt(5) strings rakhta hai: `$6$salt$hash` SHA-512-crypt hai, `$y$`
yescrypt (Ubuntu default), `$2b$` bcrypt.

```knowledge-check
{"questions": [{"id": "whh-pw-salt-q1", "type": "mcq", "prompt": "Per-user salt kisko harata hai?", "options": [{"id": "a", "text": "Kamzor passwords ko"}, {"id": "b", "text": "Pehle se bane (rainbow) tables aur saare same passwords ek saath crack karne ki ability ko"}, {"id": "c", "text": "Phishing ko"}, {"id": "d", "text": "Keyloggers ko"}], "correct": "b", "explanation": "Salt har hash ko unique banata hai, to attackers ko har ek pe alag attack karna padta hai. Ye kamzor password ko mazboot nahi banata."}]}
```

## Offline cracking

Chori ke hash ke saath attacker offline guess karta hai, bina limit aur bina log ke. Strategies, jo
kaam karta hai us order mein:

1. Asli leak hue passwords ki **wordlists** (rockyou.txt mein 14 million hain).
2. **Rules** jo shabdon ko waise badalte hain jaise log badalte hain: `Password` ->
   `Password1`, `P@ssw0rd`, `Password2024!`.
3. Known patterns ke liye **masks**: `?u?l?l?l?l?d?d?d?d` (Capital, 4 lower, 4 digits).
4. **Brute force:** sirf chhote passwords ke liye.

Tools: **John the Ripper** aur **hashcat** (GPU).

```bash
john --wordlist=rockyou.txt shadow.txt
john --show shadow.txt
hashcat -m 1800 -a 0 hashes.txt rockyou.txt      # 1800 = sha512crypt
```

Pentest mein crack hue passwords client ko dikhate hain ki unki password policy asal mein fail hai.
Crack hue passwords ka percentage report karo, passwords khud nahi.

```knowledge-check
{"questions": [{"id": "whh-pw-crack-q1", "type": "mcq", "prompt": "'Chennai@2024' 'capital, symbol, digit' policy poori karta hai, phir bhi jaldi crack kyun ho jaata hai?", "options": [{"id": "a", "text": "Ye bahut lamba hai"}, {"id": "b", "text": "Wordlist + rules (shabd, capital, @, saal) yahi pattern jaldi bana dete hain"}, {"id": "c", "text": "Hashes symbols ignore karte hain"}, {"id": "d", "text": "Nahi hota; ye mazboot hai"}], "correct": "b", "explanation": "Complexity rules predictable patterns banate hain. Length aur randomness (passphrases, password managers) kahin zyaada maayne rakhte hain."}]}
```

## Achha kaisa dikhta hai (NIST 800-63B)

- Kam se kam 8 characters (admin accounts ke liye 15 common hai), lambe passphrases (64+) allow karo.
- **Koi** forced composition rules **nahi** aur periodic forced changes **nahi**; compromise ka saboot
  mile tab badlo.
- **Naye passwords ko breached-password lists se check karo** (jaise Have I Been Pwned k-anonymity API).
- Argon2id, scrypt ya bcrypt se store karo; logins rate-limit karo; MFA do.

```knowledge-check
{"questions": [{"id": "whh-pw-nist-q1", "type": "mcq", "prompt": "NIST SP 800-63B ke hisaab se kaunsi policy recommend karoge?", "options": [{"id": "a", "text": "Har 30 din mein password change force karo"}, {"id": "b", "text": "Breach corpora mein mile passwords block karo aur lambe passphrases allow karo"}, {"id": "c", "text": "Exactly 8 characters aur 2 symbols zaroori karo"}, {"id": "d", "text": "Passwords SHA-256 se store karo"}], "correct": "b", "explanation": "Breached-password screening aur length rotation aur composition rules ko harate hain, jo users ko predictable patterns mein dhakelte hain."}]}
```
